#!/bin/bash
# macOS developer maintenance — compatible with Bash 3.2.
set -u
VERSION=2.0
DRY=0
case "${1:-}" in --dry-run) DRY=1;; --version) echo "$VERSION"; exit 0;; '') ;; *) echo 'Uso: mac-maintenance.sh [--dry-run|--version]'; exit 2;; esac

if [ "$(uname -s)" != Darwin ]; then
  printf 'Este script está destinado a macOS.\n' >&2; exit 1
fi
if [ "$(id -u)" -eq 0 ]; then
  printf 'Ejecuta como usuario normal, sin sudo.\n' >&2; exit 1
fi
if [ ! -t 0 ]; then printf 'Se requiere una terminal interactiva.\n' >&2; exit 1; fi

STATE="$HOME/.local/share/mac-maintenance"
CONFIG="$HOME/.config/mac-maintenance.conf"
THRESHOLD=5
MIN_FREE=100
KEEP_NDK=28.2.13676358
KEEP_RUNTIME=''
KEEP_DEVICE='iPhone17,1 27.2.1 (24B156)'
KEEP_STUDIO=AndroidStudio2026.2.1
load_config() {
  local k v
  [ -f "$CONFIG" ] || return 0
  while IFS='=' read -r k v || [ -n "$k" ]; do
    case "$k" in
      THRESHOLD|MIN_FREE) if [[ "$v" =~ ^[1-9][0-9]{0,3}$ ]]; then printf -v "$k" '%s' "$v"; fi;;
      KEEP_NDK|KEEP_RUNTIME|KEEP_DEVICE|KEEP_STUDIO) printf -v "$k" '%s' "$v";;
    esac
  done < "$CONFIG"
}
load_config
umask 077
mkdir -p "$STATE/reports" || exit 1
LOG=$(mktemp "$STATE/session.XXXXXX") || exit 1
START=$(date '+%Y-%m-%d %H:%M:%S')
free_kib() { df -k /System/Volumes/Data | awk 'NR==2 {print $4}'; }
BEFORE=$(free_kib)
[[ "$BEFORE" =~ ^[0-9]+$ ]] || exit 1
log() { printf '%s | %s\n' "$(date '+%H:%M:%S')" "$*" >> "$LOG"; }
confirm() { local answer; printf '%s [s/N]: ' "$1"; read -r answer || return 1; case "$answer" in s|S|si|SI|sí|Sí) return 0;; *) return 1;; esac; }
run() { printf '\n'; printf '%q ' "$@"; printf '\n'; "$@"; local rc=$?; log "Consulta: $* (rc=$rc)"; [ "$rc" -eq 0 ] || printf 'Comando terminado con código %s.\n' "$rc"; return "$rc"; }
mutate() { if [ "$DRY" -eq 1 ]; then printf '[SIMULACIÓN] '; printf '%q ' "$@"; printf '\n'; log "Simulación: $*"; return 0; fi; local rc; printf '%q ' "$@"; printf '\n'; "$@"; rc=$?; log "Operación: $* (rc=$rc)"; return "$rc"; }
size() { if [ -e "$1" ]; then du -sh "$1"; else printf 'No existe: %s\n' "$1"; fi; }
space() { df -h /System/Volumes/Data; }
have() { command -v "$1" >/dev/null 2>&1 || { printf 'Herramienta no disponible: %s\n' "$1"; return 1; }; }
# Fixed paths only; refuse symbolic links at the target or its ancestors.
safe_path() { local p="$1"; case "$p" in "$HOME"/*) ;; *) return 1;; esac; while [ "$p" != "$HOME" ]; do [ ! -L "$p" ] || return 1; p="${p%/*}"; done; }
clean_dir() { local p="$1"; [ -d "$p" ] || { printf 'No existe: %s\n' "$p"; return; }; safe_path "$p" || { printf 'Ruta no segura o enlace simbólico: %s\n' "$p"; return; }; size "$p"; if confirm "¿Eliminar definitivamente $p?"; then mutate rm -rf -- "$p"; fi; }
closed() { if pgrep -f "$1" >/dev/null 2>&1; then printf 'Se detectaron procesos relacionados. Cierra las aplicaciones/compilaciones y vuelve a intentar.\n'; return 1; fi; confirm '¿Confirmas que cerraste los IDE y procesos relacionados?'; }

report() {
  space
  local p
  for p in "$HOME/Library/Developer/Xcode/DerivedData" "$HOME/Library/Developer/Xcode/iOS DeviceSupport" "$HOME/Library/Developer/CoreSimulator/Devices" "$HOME/Library/Caches/Google" "$HOME/Library/Caches/Homebrew" "$HOME/Library/Caches/go-build" "$HOME/.gradle/caches" "$HOME/.gradle/wrapper" "$HOME/.npm" "$HOME/.dartServer/.analysis-driver" "$HOME/Library/Android/sdk/ndk" "$HOME/Library/Android/sdk/system-images" "$HOME/.android/avd" "$HOME/Library/Containers/com.docker.docker"; do size "$p"; done
}
# Selection accepts one numbered item at a time, not arbitrary paths.
select_dir() {
  local root="$1" pattern="$2" p choice i=0
  local paths=()
  [ -d "$root" ] || { printf 'No existe: %s\n' "$root"; return; }
  for p in "$root"/$pattern; do [ -d "$p" ] && [ ! -L "$p" ] || continue; paths[${#paths[@]}]="$p"; i=$((i+1)); printf '%s) ' "$i"; size "$p"; done
  [ "$i" -gt 0 ] || { printf 'No hay elementos.\n'; return; }
  printf 'Número a eliminar (0 cancela): '; read -r choice || return
  case "$choice" in ''|*[!0-9]*|0*) return;; esac
  [ "${#choice}" -le 6 ] && [ "$choice" -le "$i" ] || return
  p="${paths[$((choice-1))]}"
  case "${p##*/}" in "$KEEP_DEVICE"|"$KEEP_STUDIO") echo 'Elemento protegido por configuración.'; return;; esac
  clean_dir "$p"
}

sdk_tool() { local name="$1" root="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-$HOME/Library/Android/sdk}}"; if [ -x "$root/cmdline-tools/latest/bin/$name" ]; then printf '%s\n' "$root/cmdline-tools/latest/bin/$name"; else command -v "$name"; fi; }
android_menu() {
  local sdk avd pkg name
  printf '\n1) Listar paquetes instalados\n2) Desinstalar un NDK o imagen de sistema\n3) Listar AVD\n4) Eliminar un AVD\n0) Volver\nOpción: '; read -r opt || return
  case "$opt" in
    1) sdk=$(sdk_tool sdkmanager) && run "$sdk" --list_installed;;
    2) sdk=$(sdk_tool sdkmanager) || { echo 'sdkmanager no disponible. Usa SDK Manager de Android Studio.'; return; }; run "$sdk" --list_installed || return; printf 'ID exacto del paquete (ndk;... o system-images;...): '; read -r pkg || return; case "$pkg" in ndk\;?*|system-images\;?*) ;; *) echo 'Paquete no permitido.'; return;; esac; if [ "$pkg" = "ndk;$KEEP_NDK" ]; then echo 'NDK protegido por configuración.'; return; fi; printf 'Comprueba que ningún proyecto necesita este NDK y que ningún AVD usa esta imagen.\n'; if confirm '¿Desinstalar este paquete?'; then mutate "$sdk" --uninstall "$pkg"; fi;;
    3) avd=$(sdk_tool avdmanager) && run "$avd" list avd;;
    4) avd=$(sdk_tool avdmanager) || return; run "$avd" list avd || return; printf 'Nombre exacto del AVD: '; read -r name || return; [ -n "$name" ] || return; printf 'Cierra el emulador. Se perderán sus datos locales.\n'; if confirm "¿Eliminar AVD $name?"; then mutate "$avd" delete avd -n "$name"; fi;;
  esac
}
docker_menu() {
  have docker || return
  local ctx endpoint
  ctx=$(docker context show) || return
  endpoint=$(docker context inspect "$ctx" --format '{{.Endpoints.docker.Host}}') || return
  case "$endpoint" in unix://*) ;; *) echo 'Contexto no local; cancelado.'; return;; esac
  if [ -n "${DOCKER_HOST:-}" ] || [ -n "${DOCKER_CONTEXT:-}" ]; then echo 'Desactiva DOCKER_HOST/DOCKER_CONTEXT para evitar destinos inesperados.'; return; fi
  run docker system df || return
  printf '\n1) Limpiar build cache no utilizada\n2) Revisar volúmenes\n3) Eliminar UN volumen sin contenedores asociados\n0) Volver\nOpción: '; local opt vol phrase links; read -r opt || return
  case "$opt" in
    1) confirm '¿Eliminar toda la build cache no utilizada?' && mutate docker builder prune -a;;
    2) run docker system df -v;;
    3) run docker volume ls --filter dangling=true || return; printf 'Nombre exacto del volumen: '; read -r vol || return; [ -n "$vol" ] || return; run docker volume inspect "$vol" || return; links=$(docker ps -aq --filter "volume=$vol") || return; [ -z "$links" ] || { echo 'Volumen asociado a contenedores; cancelado.'; return; }; printf 'Se perderán permanentemente bases de datos y otros datos del volumen. Escribe ELIMINAR para continuar: '; read -r phrase || return; [ "$phrase" = ELIMINAR ] && mutate docker volume rm -- "$vol";;
  esac
}

diagnose_thresholds() {
  local p k free
  for p in "$HOME/Library/Developer/Xcode/DerivedData" "$HOME/Library/Developer/Xcode/iOS DeviceSupport" "$HOME/Library/Caches/Google" "$HOME/Library/Caches/Homebrew" "$HOME/.gradle/caches" "$HOME/.npm" "$HOME/.dartServer/.analysis-driver" "$HOME/Library/Android/sdk/ndk" "$HOME/Library/Android/sdk/system-images" "$HOME/.android/avd" "$HOME/Library/Containers/com.docker.docker"; do
    [ -d "$p" ] || continue
    k=$(du -sk "$p" | awk 'NR==1 {print $1}')
    [[ "$k" =~ ^[0-9]+$ ]] || continue
    if [ "$k" -ge $((THRESHOLD*1048576)) ]; then printf 'AVISO: %s supera %s GiB (%s KiB)\n' "$p" "$THRESHOLD" "$k"; fi
  done
  free=$(free_kib); if [[ "$free" =~ ^[0-9]+$ ]] && [ "$free" -lt $((MIN_FREE*1048576)) ]; then echo "AVISO: espacio libre inferior a $MIN_FREE GiB"; fi
}
settings() {
  local k v
  echo "Configuración actual: $CONFIG"
  for k in THRESHOLD MIN_FREE KEEP_NDK KEEP_RUNTIME KEEP_DEVICE KEEP_STUDIO; do
    printf '%s [%s] (Enter conserva, - desactiva protección): ' "$k" "${!k}"
    read -r v || return
    [ -n "$v" ] || continue
    case "$k" in THRESHOLD|MIN_FREE) [[ "$v" =~ ^[1-9][0-9]{0,3}$ ]] || { echo 'Valor inválido'; continue; };; *) [ "$v" != '-' ] || v='';; esac
    printf -v "$k" '%s' "$v"
  done
  if [ "$DRY" -eq 1 ]; then echo 'Configuración modificada solo en memoria.'; return; fi
  mkdir -p "$HOME/.config" || return
  if [ -L "$CONFIG" ]; then echo 'Configuración es un enlace; cancelado.'; return; fi
  { for k in THRESHOLD MIN_FREE KEEP_NDK KEEP_RUNTIME KEEP_DEVICE KEEP_STUDIO; do printf '%s=%s\n' "$k" "${!k}"; done; } > "$CONFIG"
}
quick() {
  echo 'Mantenimiento rápido: Go, DerivedData y Dart. Cada paso es opcional.'
  if have go && confirm '¿Limpiar caché de Go?'; then mutate go clean -cache; fi
  if closed 'Xcode|XCBBuildService|xcodebuild'; then clean_dir "$HOME/Library/Developer/Xcode/DerivedData"; fi
  if closed 'analysis_server|dart language-server|Visual Studio Code|Android Studio'; then clean_dir "$HOME/.dartServer/.analysis-driver"; fi
}
export_report() {
  local after delta file
  after=$(free_kib); [[ "$after" =~ ^[0-9]+$ ]] || return 1
  delta=$((after-BEFORE))
  file=$(mktemp "$STATE/reports/report-$(date +%Y%m%d-%H%M%S).XXXXXX") || return 1
  { printf '# Mantenimiento macOS v%s\n\n- Inicio: %s\n- Medición: %s\n- Modo simulación actual: %s\n- Libre inicial: %s KiB\n- Libre final: %s KiB\n- Variación neta: %s KiB\n\n' "$VERSION" "$START" "$(date)" "$DRY" "$BEFORE" "$after" "$delta"; printf '## Registro de operaciones\n\n```text\n'; cat "$LOG"; printf '```\n\n## Disco\n\n```text\n'; space; printf '```\n'; } > "$file"
  mv "$file" "$file.md" || return 1
  echo "Reporte: $file.md"
}
finish() {
  local after
  after=$(free_kib)
  if [[ "$after" =~ ^[0-9]+$ ]]; then
    printf '%s\t%s\t%s\t%s\n' "$START" "$BEFORE" "$after" "$((after-BEFORE))" >> "$STATE/history.tsv"
    export_report
  fi
  rm -f -- "$LOG"
}
trap finish EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
while :; do
  printf '\nVersión %s | Simulación: %s (1=activa)\n' "$VERSION" "$DRY"
  printf '\n===== MANTENIMIENTO macOS =====\n'
  cat <<'MENU'
1) Diagnóstico de almacenamiento (solo lectura)
2) Xcode: limpiar DerivedData
3) Xcode: seleccionar DeviceSupport antiguo
4) Xcode: gestionar runtimes de simuladores
5) Android Studio: seleccionar caché de una versión antigua
6) Android SDK / NDK / AVD
7) Gradle: limpiar caché
8) Homebrew: previsualizar y limpiar
9) Go: limpiar build cache
10) npm: verificar o limpiar caché
11) Docker: mantenimiento
12) Dart: limpiar caché del analizador
13) Yarn Classic: limpiar caché
14) Flutter Doctor (puede actualizar cachés)
15) Mantenimiento rápido (confirmación individual)
16) Activar/desactivar simulación
17) Configuración y protecciones
18) Consultar historial
19) Exportar reporte Markdown
20) Revisar umbrales
0) Salir
MENU
  printf 'Opción: '; read -r option || break
  case "$option" in
    1) report; diagnose_thresholds;;
    2) closed 'Xcode|XCBBuildService|xcodebuild' && clean_dir "$HOME/Library/Developer/Xcode/DerivedData";;
    3) printf 'Conserva el soporte de dispositivos físicos actuales y los símbolos que necesites para fallos antiguos.\n'; closed 'Xcode|xcodebuild' && select_dir "$HOME/Library/Developer/Xcode/iOS DeviceSupport" '*';;
    4) have xcrun || continue; run xcrun simctl runtime list || continue; run xcrun simctl help runtime delete; printf 'Cierra Xcode y Simulator. Escribe el UUID exacto de un runtime antiguo (vacío cancela): '; read -r uuid || break; if [[ "$uuid" =~ ^[[:xdigit:]]{8}-[[:xdigit:]]{4}-[[:xdigit:]]{4}-[[:xdigit:]]{4}-[[:xdigit:]]{12}$ ]] && [ "$uuid" != "$KEEP_RUNTIME" ] && closed 'Xcode|Simulator.app|xcodebuild' && confirm "¿Eliminar runtime $uuid? Los dispositivos asociados dejarán de estar disponibles."; then mutate xcrun simctl runtime delete "$uuid"; fi;;
    5) printf 'Comprueba la versión actual del IDE. Eliminar una carpeta puede borrar Local History.\n'; closed 'Android Studio|studio.app' && select_dir "$HOME/Library/Caches/Google" 'AndroidStudio*';;
    6) android_menu;;
    7) printf 'Detén los daemons con ./gradlew --stop en los proyectos correspondientes. Las dependencias volverán a descargarse.\n'; closed 'GradleDaemon|GradleWrapperMain|Android Studio|studio.app' && clean_dir "$HOME/.gradle/caches";;
    8) have brew || continue; { if [ "$DRY" -eq 1 ]; then echo "Simulación: brew cleanup --prune=all"; else run brew cleanup --prune=all --dry-run; fi; } && confirm '¿Aplicar limpieza de Homebrew, incluidas versiones antiguas?' && mutate brew cleanup --prune=all;;
    9) have go || continue; size "$(go env GOCACHE)"; confirm '¿Limpiar build cache de Go?' && mutate go clean -cache;;
    10) have npm || continue; run npm config get cache; mutate npm cache verify; confirm '¿Vaciar además la caché de npm? Se volverán a descargar paquetes.' && mutate npm cache clean --force;;
    11) docker_menu;;
    12) closed 'analysis_server|dart language-server|Visual Studio Code|Android Studio' && clean_dir "$HOME/.dartServer/.analysis-driver";;
    13) have yarn || continue; version=$(yarn --version) || continue; case "$version" in 1.*) confirm '¿Limpiar caché de Yarn Classic?' && mutate yarn cache clean;; *) printf 'Yarn %s: no se aplica limpieza automática.\n' "$version";; esac;;
    14) have flutter && mutate flutter doctor -v;;
    15) quick;;
    16) DRY=$((1-DRY)); log "Simulación=$DRY";;
    17) settings;;
    18) if [ -f "$STATE/history.tsv" ]; then printf 'Inicio | Libre inicial GiB | Libre final GiB | Variación GiB\n'; awk -F '\t' '{printf "%s | %.2f | %.2f | %+.2f\n",$1,$2/1048576,$3/1048576,$4/1048576}' "$STATE/history.tsv"; else echo 'Sin sesiones anteriores.'; fi;;
    19) export_report;;
    20) diagnose_thresholds;;
    0) break;;
    *) printf 'Opción inválida.\n';;
  esac
  printf '\nEstado actual del disco:\n'; space
  printf '\nEnter para volver al menú...'; read -r dummy || break
done
printf '\nEstado final:\n'; space
