package i18n

var spanish = map[string]string{
	"help": `Chalchi Tools

Uso
  chalchi --help
  chalchi version [--json]
  chalchi config validate [--config RUTA] [--json]

Comandos
  version          Muestra la versión de la compilación.
  config validate  Valida la configuración sin guardar cambios.

Opciones
  -h, --help       Muestra la ayuda.
  --lang           Elige en o es.
  --log-level      Elige debug, info, warn o error.
  --config RUTA    Lee este archivo en lugar de la configuración del usuario.
  --json           Muestra el resultado en formato JSON.`,
	"valid":              "Configuración válida (idioma %s, nivel de registro %s).",
	"invalid_arguments":  "Argumentos inválidos. Ejecuta chalchi --help.",
	"invalid_config":     "Configuración inválida. Revisa el esquema, los valores y el tipo de archivo.",
	"config_read_failed": "No se pudo leer el archivo de configuración.",
	"output_failed":      "No se pudo escribir el resultado.",
	"interrupted":        "Operación interrumpida.",
	"terminated":         "Operación terminada.",
}
