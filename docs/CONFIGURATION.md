# Configuration schema 1

`chalchi config validate` reads `chalchi/config.yaml` under `os.UserConfigDir()`. On macOS that is the user's Library/Application Support directory. An absent implicit file selects built-in defaults. An explicit `--config PATH` replaces discovery. A missing explicit file is an operational error. A relative path is used only when explicitly requested. No current-directory search, shell expansion, migration or file creation occurs.

| Setting | Default | Environment | Flag |
| --- | --- | --- | --- |
| `general.language` | `en` | `CHALCHI_LANG` | `--lang` |
| `logging.level` | `info` | `CHALCHI_LOG_LEVEL` | `--log-level` |

Apply typed defaults, the selected file, allowlisted environment and explicitly supplied flags in that order. The final value wins, including explicit zero where permitted. Language is `en` or `es`. Logging is `debug`, `info`, `warn` or `error`. Only debug adds structured success diagnostics to stderr. Help and version use only defaults and explicit flags. Validation reports the effective language and log level without echoing the file contents.

## File rules

Use [the complete reference](../configs/default.yaml). A supplied file must contain one YAML mapping with integer `version: 1`. Other fields are optional. The file limit is 64 KiB. Use a regular file and a path without symbolic links. Reject duplicate or unknown keys, wrong scalar types, nulls, multiple documents, explicit tags, anchors, aliases and merges. The parser limits nesting to eight levels. Values follow the structure of the reference file.

- Use Go duration syntax. The experimental copy delay defaults to `250ms` and permits `0`. Backoff and network timeout must be positive. Retries can be zero. Reject exponential schedules that overflow a Go duration. The consecutive error limit, GiB thresholds and history retention must be positive integers. Only `sha256` is allowed.
- Protected version lists contain nonempty strings without control characters. Empty lists grant no permission to delete.
- Cleanup preview, confirmation, active version detection, protection of release and unknown archives and refusal of active builds must remain enabled. Dependency removal must remain disabled. Settings never grant destructive or public-network authorization.

The validator checks future settings without invoking those features. Invalid input produces a generic diagnostic to protect private data. If the file cannot be read or parsed, an explicit language flag or a valid language environment override still selects the diagnostic language.

## Network utilities · v0.2.x

Network operations use the same file selection and validation as `config validate`. Both network keys are optional, YAML-only settings. Existing version 1 documents inherit omitted defaults. There are no provider or timeout flags or application environment overrides.

- `network.timeout` defaults to `5s` and must be a positive Go duration. It bounds the public operation through the final body read.
- `network.public_ip_provider` defaults to `https://api64.ipify.org` (one IPv4 or IPv6). Alternatives are `https://api.ipify.org` (IPv4) and `https://api6.ipify.org` (IPv6). Only these exact strings are accepted. Even a trailing slash, custom port, credentials, query or fragment is invalid.

Validation never contacts a provider. Only an explicit true `--public` or `--all` enables outbound access. The transport checks the [proxy environment](SECURITY.md#proxy-syntax-in-v021) only for an authorized lookup. A malformed proxy causes an operational error during lookup and has no effect on offline commands or YAML validation.
