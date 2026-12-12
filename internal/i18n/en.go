package i18n

var english = map[string]string{
	"help": `Chalchi Tools

Usage
  chalchi --help
  chalchi version [--json]
  chalchi config validate [--config PATH] [--json]

Commands
  version          Show the build version.
  config validate  Check settings without saving changes.

Options
  -h, --help       Show help.
  --lang           Select en or es.
  --log-level      Select debug, info, warn or error.
  --config PATH    Read this file instead of the user configuration.
  --json           Print a machine-readable result.`,
	"valid":              "Configuration valid (language %s, log level %s).",
	"invalid_arguments":  "Invalid arguments. Run chalchi --help.",
	"invalid_config":     "Invalid configuration. Check the schema, values and file type.",
	"config_read_failed": "Could not read the configuration file.",
	"output_failed":      "Could not write the result.",
	"interrupted":        "Operation interrupted.",
	"terminated":         "Operation terminated.",
}
