package i18n

var spanish = map[string]string{
	"help": `Chalchi Tools

Uso
  chalchi --help
  chalchi version [--json]
  chalchi network ip --help
  chalchi network interfaces [--json]
  chalchi config validate [--config RUTA] [--json]

Comandos
  version          Muestra la versión de la compilación.
  network          Consulta IP e interfaces sin conexión de forma predeterminada.
  config validate  Valida la configuración sin guardar cambios.

Opciones
  -h, --help       Muestra la ayuda.
  --lang           Elige en o es.
  --log-level      Elige debug, info, warn o error.
  --config RUTA    Lee este archivo en lugar de la configuración del usuario.
  --json           Muestra el resultado en formato JSON.`,
	"valid":                        "Configuración válida (idioma %s, nivel de registro %s).",
	"invalid_arguments":            "Argumentos inválidos. Ejecuta chalchi --help.",
	"invalid_config":               "Configuración inválida. Revisa el esquema, los valores y el tipo de archivo.",
	"config_read_failed":           "No se pudo leer el archivo de configuración.",
	"output_failed":                "No se pudo escribir el resultado.",
	"interrupted":                  "Operación interrumpida.",
	"terminated":                   "Operación terminada.",
	"operation_failed":             "La operación falló.",
	"network_failed":               "Fallaron las operaciones de red.",
	"interface_not_found":          "No se encontró la interfaz.",
	"interface_enumeration_failed": "No se pudieron enumerar las interfaces de red.",
	"interface_addresses_failed":   "No se pudieron leer todas las direcciones de interfaz.",
	"addresses_unavailable":        "Direcciones no disponibles",
	"public_ip_timeout":            "Se agotó el tiempo para consultar la IP pública.",
	"public_ip_tls_error":          "Falló la conexión TLS al consultar la IP pública.",
	"public_ip_redirect":           "Se rechazó la redirección del proveedor de IP pública.",
	"public_ip_http_error":         "Estado HTTP inesperado del proveedor de IP pública.",
	"public_ip_invalid_response":   "Respuesta de IP pública inválida.",
	"public_ip_response_too_large": "La respuesta de IP pública supera los 128 bytes.",
	"public_ip_request_failed":     "Falló la consulta de IP pública.",
	"local_title":                  "Direcciones IP locales",
	"interfaces_title":             "Interfaces de red",
	"empty_interfaces":             "No hay interfaces coincidentes.",
	"public_title":                 "IP pública",
	"routes_title":                 "Rutas predeterminadas",
	"up":                           "habilitada",
	"down":                         "deshabilitada",
	"running":                      "en operación",
	"not_running":                  "sin operar",
	"loopback":                     "bucle local",
	"point_to_point":               "punto a punto",
	"link_local":                   "enlace local",
	"private":                      "privada",
	"shared":                       "compartida",
	"global":                       "unidifusión global",
	"multicast":                    "multidifusión",
	"unspecified":                  "sin especificar",
	"special":                      "uso especial",
	"none":                         "ninguna",
	"unavailable":                  "no disponible",
	"unsupported":                  "sin soporte",
	"ambiguous":                    "ambigua",
	"resolved":                     "identificada",
	"scoped":                       "restringidas por interfaz",
	"network_help": `Utilidades de red

Uso
  chalchi network ip [--local | --public | --all] [--interface NOMBRE]
  chalchi network interfaces

  --local             Lista direcciones sin bucle local y sin conexión (predeterminado).
  --interface NOMBRE  Selecciona una interfaz local, incluso de bucle local.
  interfaces          Lista todas las interfaces y rutas predeterminadas sin conexión.
  --public            Consulta una IP pública mediante HTTPS en ipify.
  --all               Incluye el inventario completo y la consulta pública.

Solo --public y --all contactan a ipify. El servicio ve la IP de salida,
que puede corresponder a una VPN, NAT o proxy. El estado de la interfaz
no garantiza conectividad.
Usa --config RUTA, --json, --lang en|es o --log-level debug|info|warn|error.`,
}
