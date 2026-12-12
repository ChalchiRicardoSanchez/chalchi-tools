#!/bin/bash
# Safe File Copy v1.1 — macOS (Bash 3.2+, invocable desde zsh)
set -u
umask 077
PAUSE=1
RETRIES=3
LOGDIR="$HOME/Scripts/logs/safe-copy"
mkdir -p "$LOGDIR" || exit 1
LOG=$(mktemp "$LOGDIR/transfer-$(date +%Y%m%d-%H%M%S).XXXXXX") || exit 1
MANIFEST=$(mktemp -t safecopy) || exit 1
TMP=''
cleanup() { if [ -n "$TMP" ] && [ "${DEST_DEVICE:-}" != "" ] && check_dest; then rm -f -- "$TMP"; fi; rm -f -- "$MANIFEST"; }
trap cleanup EXIT
trap 'echo "Interrumpido. Puedes volver a ejecutar el script."; exit 130' INT TERM
say() { printf '%s\n' "$*"; printf '%s %s\n' "$(date '+%F %T')" "$*" >> "$LOG"; }
fail() { say "ERROR: $*"; exit 1; }
hash_file() { local out; out=$(/usr/bin/shasum -a 256 < "$1") || return 1; printf '%s' "${out%% *}"; }
# Optional CLI: safe-copy.sh DEST SOURCE [SOURCE...]
if [ "$#" -gt 0 ]; then
  [ "$#" -ge 2 ] || fail 'Uso: safe-copy.sh DEST ORIGEN [ORIGEN...]'
  DEST=$1; shift; SOURCES=("$@")
else
  RAW=$(/usr/bin/osascript <<'APPLESCRIPT'
set chosen to choose folder with prompt "Selecciona las carpetas de origen (mantén Command para seleccionar varias)" with multiple selections allowed
set output to ""
repeat with f in chosen
 set output to output & POSIX path of f & linefeed
end repeat
return output
APPLESCRIPT
) || exit 1
  SOURCES=(); while IFS= read -r p; do [ -z "$p" ] || SOURCES+=("$p"); done <<< "$RAW"
  DEST=$(/usr/bin/osascript -e 'POSIX path of (choose folder with prompt "Selecciona la carpeta de destino en el disco externo")') || exit 1
fi
DEST=$(cd -- "$DEST" && pwd -P) || fail 'Destino no accesible'
[ "$DEST" != / ] || fail 'No uses la raíz del sistema como destino'
DEST_DEVICE=$( /usr/bin/stat -f '%d' "$DEST") || fail 'No se pudo identificar el destino'
check_dest() { [ -d "$DEST" ] && [ "$(/usr/bin/stat -f '%d' "$DEST" 2>/dev/null)" = "$DEST_DEVICE" ]; }
ROOTS=(); NAMES=(); total=0; bytes=0
for source in "${SOURCES[@]}"; do
  src=$(cd -- "$source" && pwd -P) || fail "Origen no accesible: $source"
  name=${src##*/}; [ -n "$name" ] || fail 'Origen inválido'
  for old in "${NAMES[@]+${NAMES[@]}}"; do [ "$old" != "$name" ] || fail "Dos carpetas con el mismo nombre: $name"; done
  case "$DEST/" in "$src/"*) fail 'El destino está dentro del origen';; esac
  case "$src/" in "$DEST/$name/"*) fail 'El origen coincide con la carpeta de destino';; esac
  for old in "${ROOTS[@]+${ROOTS[@]}}"; do
    [ -n "$old" ] || continue
    case "$src/" in "$old/"*) fail "Orígenes anidados: $src";; esac
    case "$old/" in "$src/"*) fail "Orígenes anidados: $old";; esac
  done
  ROOTS+=("$src"); NAMES+=("$name")
  /usr/bin/find "$src" -type f ! -name '.DS_Store' ! -name '._*' -print0 >> "$MANIFEST" || fail 'No se pudo inventariar el origen'
done
while IFS= read -r -d '' f; do
  n=$(/usr/bin/stat -f '%z' "$f") || fail "No se pudo leer tamaño: $f"
  total=$((total+1)); bytes=$((bytes+n))
done < "$MANIFEST"
[ "$total" -gt 0 ] || fail 'No se encontraron archivos'
# Ensure no symlink in a destination directory chain, and create one level at a time.
ensure_dir() {
  local rel=$1 part cur="$DEST" rest="$1"
  while [ -n "$rest" ]; do
    part=${rest%%/*}; if [ "$rest" = "$part" ]; then rest=''; else rest=${rest#*/}; fi
    [ -n "$part" ] && [ "$part" != . ] && [ "$part" != .. ] || return 1
    cur="$cur/$part"; check_dest || return 1
    [ ! -L "$cur" ] || return 1
    [ -d "$cur" ] || mkdir -- "$cur" || return 1
  done
}
say 'SAFE FILE COPY v1.1'
for src in "${ROOTS[@]}"; do say "Origen: $src"; done
say "Destino: $DEST"
say "Archivos: $total | Bytes totales: $bytes | SHA-256 | Pausa: ${PAUSE}s | Reintentos: $RETRIES"
/bin/df -h "$DEST"
printf '¿Iniciar copia sin sobrescribir archivos diferentes? [s/N] '; read -r answer
case "$answer" in s|S|si|SI|sí) ;; *) exit 0;; esac
copied=0; skipped=0; errors=0; retries=0; i=0; streak=0
while IFS= read -r -d '' f; do
  pause_this=1; i=$((i+1)); check_dest || fail 'El volumen de destino se desconectó o cambió'
  for idx in "${!ROOTS[@]}"; do
    src=${ROOTS[$idx]}; case "$f" in "$src/"*) break;; esac
  done
  rel=${NAMES[$idx]}/${f#"$src/"}; target="$DEST/$rel"; dir=${target%/*}
  say "[$i/$total] ($((i*100/total))%) $rel"
  if ! ensure_dir "${rel%/*}"; then fail "No se pudo preparar el destino: $dir"; fi
  if ! original=$(hash_file "$f" 2>>"$LOG"); then
    say '  ERROR de lectura en origen'; errors=$((errors+1)); streak=$((streak+1))
  elif [ -e "$target" ] || [ -L "$target" ]; then
    if [ -f "$target" ] && [ ! -L "$target" ] && actual=$(hash_file "$target" 2>>"$LOG") && [ "$actual" = "$original" ]; then
      say '  OK: existente, SHA-256 idéntico'; skipped=$((skipped+1)); streak=0; pause_this=0
    else
      say '  CONFLICTO: existente diferente o ilegible; no se sobrescribe'; errors=$((errors+1)); streak=$((streak+1))
    fi
  else
    attempt=0; success=0
    while [ "$attempt" -le "$RETRIES" ]; do
      check_dest || fail 'El volumen de destino se desconectó o cambió'
      if [ "$attempt" -gt 0 ]; then retries=$((retries+1)); say "  Reintento $attempt/$RETRIES"; sleep 2; fi
      if ! TMP=$(mktemp "$dir/.safecopy.XXXXXXXX" 2>>"$LOG"); then
        TMP=''
        say "  Falló mktemp en $dir; consulta el log"
        attempt=$((attempt+1))
        continue
      fi
      if /bin/cp -pX "$f" "$TMP" >>"$LOG" 2>&1 && actual=$(hash_file "$TMP" 2>>"$LOG") && [ "$actual" = "$original" ] && check_dest && [ ! -e "$target" ] && [ ! -L "$target" ] && /bin/mv -n "$TMP" "$target" >>"$LOG" 2>&1 && [ ! -e "$TMP" ]; then
        TMP=''; success=1; break
      fi
      say '  Falló copia, verificación o publicación; consulta el log'
      check_dest || fail 'El volumen de destino se desconectó o cambió'
      rm -f -- "$TMP" || fail 'No se pudo limpiar el temporal'; TMP=''; attempt=$((attempt+1))
    done
    if [ "$success" -eq 1 ]; then say '  OK: copiado y verificado'; copied=$((copied+1)); streak=0
    else say '  ERROR definitivo'; errors=$((errors+1)); streak=$((streak+1)); fi
  fi
  if [ "$streak" -ge 3 ]; then say 'Detención preventiva: tres archivos consecutivos con error o conflicto'; break; fi
  [ "$i" -eq "$total" ] || [ "$pause_this" -eq 0 ] || sleep "$PAUSE"
done < "$MANIFEST"
say "RESUMEN: copiados=$copied | existentes verificados=$skipped | errores=$errors | pendientes=$((total-i)) | reintentos=$retries"
say "Registro: $LOG"
[ "$errors" -eq 0 ] && [ "$i" -eq "$total" ] || exit 1
say 'Transferencia completada. Conserva los originales hasta comprobar el respaldo.'
