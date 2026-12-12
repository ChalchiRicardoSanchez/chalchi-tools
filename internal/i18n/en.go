package i18n

var english = map[string]string{
	"help": `Chalchi Tools

Usage
  chalchi --help
  chalchi version [--json]
  chalchi network ip --help
  chalchi network interfaces [--json]
  chalchi config validate [--config PATH] [--json]

Commands
  version          Show the build version.
  network          Inspect IP addresses and interfaces offline by default.
  config validate  Check settings without saving changes.

Options
  -h, --help       Show help.
  --lang           Select en or es.
  --log-level      Select debug, info, warn or error.
  --config PATH    Read this file instead of the user configuration.
  --json           Print a machine-readable result.`,
	"valid":                        "Configuration valid (language %s, log level %s).",
	"invalid_arguments":            "Invalid arguments. Run chalchi --help.",
	"invalid_config":               "Invalid configuration. Check the schema, values and file type.",
	"config_read_failed":           "Could not read the configuration file.",
	"output_failed":                "Could not write the result.",
	"interrupted":                  "Operation interrupted.",
	"terminated":                   "Operation terminated.",
	"operation_failed":             "Operation failed.",
	"network_failed":               "Network operations failed.",
	"interface_not_found":          "Interface not found.",
	"interface_enumeration_failed": "Could not list network interfaces.",
	"interface_addresses_failed":   "Could not read all interface addresses.",
	"addresses_unavailable":        "Addresses unavailable",
	"public_ip_timeout":            "Public IP lookup timed out.",
	"public_ip_tls_error":          "TLS connection failed during public IP lookup.",
	"public_ip_redirect":           "Public IP provider redirect refused.",
	"public_ip_http_error":         "Unexpected HTTP status from the public IP provider.",
	"public_ip_invalid_response":   "Invalid public IP response.",
	"public_ip_response_too_large": "Public IP response exceeds 128 bytes.",
	"public_ip_request_failed":     "Public IP request failed.",
	"local_title":                  "Local IP addresses",
	"interfaces_title":             "Network interfaces",
	"empty_interfaces":             "No matching interfaces.",
	"public_title":                 "Public IP",
	"routes_title":                 "Default routes",
	"up":                           "enabled",
	"down":                         "disabled",
	"running":                      "running",
	"not_running":                  "not running",
	"loopback":                     "loopback",
	"point_to_point":               "point-to-point",
	"link_local":                   "link-local",
	"private":                      "private",
	"shared":                       "shared",
	"global":                       "global unicast",
	"multicast":                    "multicast",
	"unspecified":                  "unspecified",
	"special":                      "special use",
	"none":                         "none",
	"unavailable":                  "unavailable",
	"unsupported":                  "unsupported",
	"ambiguous":                    "ambiguous",
	"resolved":                     "resolved",
	"scoped":                       "interface-scoped",
	"network_help": `Network utilities

Usage
  chalchi network ip [--local | --public | --all] [--interface NAME]
  chalchi network interfaces

  --local           List non-loopback addresses offline (default).
  --interface NAME  Select one local interface, including loopback.
  interfaces        List all interfaces and default routes offline.
  --public          Request one public IP from ipify over HTTPS.
  --all             Include the full inventory and public lookup.

Only --public and --all contact ipify. It sees the egress IP, which may
belong to a VPN, NAT or proxy. Up and running do not prove connectivity.
Use --config PATH, --json, --lang en|es or --log-level debug|info|warn|error.`,
}
