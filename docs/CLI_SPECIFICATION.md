# CLI specification

## v0.1.0

```text
chalchi
chalchi --help
chalchi version [--json]
chalchi config validate [--config PATH] [--json]
```

Use `--lang en|es` and `--log-level debug|info|warn|error`. English and info are defaults. Bare invocation shows help. Help and version use built-ins and explicit flags only. They ignore user files and environment overrides. The version is `dev` for development builds. All commands are noninteractive. See [configuration](CONFIGURATION.md).

Human results go to stdout. Diagnostics and structured debug logs go to stderr. Errors omit raw input, paths and parser details. Help takes precedence over JSON and always displays human text. JSON mode writes one object on stdout after a recognized request. Invalid syntax before JSON selection can produce only a stderr diagnostic. Stable examples follow.

```json
{"schema_version":1,"status":"ok","version":"dev"}
```

```json
{"schema_version":1,"status":"ok","language":"en","log_level":"info"}
```

```json
{"schema_version":1,"status":"error","code":"invalid_config"}
```

| Exit | Code | Meaning |
| --- | --- | --- |
| 0 | — | Success |
| 1 | `config_read_failed` or `output_failed` | Operational failure, including missing explicit input or a failed output stream |
| 2 | `invalid_arguments` or `invalid_config` | Invalid usage or settings |
| 130 | `interrupted` | SIGINT or programmatic context cancellation, including deadlines |
| 143 | `terminated` | SIGTERM on Unix |

A failed stream may prevent delivery of a result. On non-Unix targets request only the Go interrupt notification where supported. Other signals follow host behavior. Cancellation is cooperative. It cannot interrupt every blocking OS call or guarantee a report after forced termination.

## v0.2.x · Network utilities

```text
chalchi network
chalchi network ip [--local | --public | --all] [--interface NAME]
chalchi network interfaces
```

Both leaf commands accept `--json`, `--config PATH`, `--lang en|es` and `--log-level`. Bare network and help display human help without reading settings or using the network. No positional arguments. Only one enabled mode is allowed. An explicit false does not enable a mode.

- Bare ip and --local group all non-loopback addresses by interface. --interface selects one exact nonempty name, including loopback, only in local mode. A missing interface is an operational error.
- interfaces includes all interfaces, even down, loopback and unnumbered ones. --all requests this inventory plus one public lookup, in that order. --public skips local discovery entirely. See [security](SECURITY.md) before use.
- A successful empty enumeration is valid. Failures reading individual interface addresses retain available results. In v0.2.1 human output marks each affected interface with “Addresses unavailable” or “Direcciones no disponibles”. One localized address diagnostic goes to stderr, even if multiple interfaces are affected. Missing route information alone is not a failure.

JSON retains schema_version 1. Successful and partial reports include command (network.ip or network.interfaces) and only the available requested sections. local.interfaces is ordered by index and name. Each entry has name, index, up, running, loopback, point_to_point and addresses (address, prefix_length, family, scope, optional zone). A failed address read marks the entry with address_error and reports interface_addresses_failed. Families are ipv4 and ipv6. Scopes are loopback, link_local, private, shared, global, multicast, unspecified and special. local.routes has ipv4 and ipv6, each with status (resolved, ambiguous, none, unavailable or unsupported), interfaces (general candidates) and scoped_interfaces. Route information is system-wide even when addresses are filtered. public has address and family. Empty lists are arrays.

A resolved family has one general candidate. Ambiguous means several general candidates. None means no applicable general route. Unavailable covers a failed read or inconsistent snapshot. Unsupported means no adapter. Scoped candidates appear separately and cannot establish a general route. Interface up and running flags describe administrative and OS-reported state independently.

A complete result has status ok and exits 0. A partial result has status partial, errors with operation and code, and exits 1. Total failure has status error and code, with per-operation errors when multiple operations failed. Codes include interface_not_found, interface_enumeration_failed, interface_addresses_failed, network_failed, public_ip_timeout, public_ip_tls_error, public_ip_redirect, public_ip_http_error, public_ip_invalid_response, public_ip_response_too_large and public_ip_request_failed. Unexpected operational failures use operation_failed. Existing argument, settings, output and signal codes take precedence. Parent cancellation discards results and stops further work.

For public lookups, a failed TLS handshake or certificate check yields `public_ip_tls_error`. An invalid proxy, refused proxy authentication or ordinary connection failure yields `public_ip_request_failed`. A provider HTTP error after a successful handshake is distinct from both. A lookup deadline yields `public_ip_timeout`. Parent interruption or termination takes precedence.

## Future commands

```
chalchi copy --source SRC1 --source SRC2 --destination DEST
chalchi copy --source SRC --destination DEST --delay 250ms --retries 3 --yes
chalchi copy --source SRC --destination DEST --manifest-out NEW_FILE --yes --json
chalchi copy --source SRC --destination DEST --dry-run
chalchi copy --source SRC --destination DEST --verify-only
chalchi copy --destination DEST --verify-only --manifest-in REFERENCE
chalchi dev scan --path .
chalchi dev clean dotnet --path . --dry-run
chalchi dev clean dotnet --path . --apply
chalchi dev clean dotnet --path . --apply --yes
chalchi cleanup --dry-run
chalchi system info
```
Cleanup defaults to preview; --apply is required for writes and --yes only bypasses confirmation, not validation. The future [Safe Copy contract](SAFE_COPY.md#future-cli-and-read-only-boundary) specifies the mode combinations, confirmation, partial reports and cancellation. Conflicts and uncertain outcomes are operational failures. Bare chalchi opens interactive menu when TUI exists; otherwise help. Noninteractive invocations never hang waiting for input. These are planned interfaces, not existing commands.

Additional proposed commands (not implemented):
```
chalchi cleanup xcode --dry-run
chalchi cleanup android --dry-run
chalchi cleanup docker --dry-run
chalchi cleanup history
chalchi cleanup report
```
Cleanup --dry-run cannot be disabled interactively. Report export is an explicit local write; strict preview does not create persistent state. Docker volume removal requires separate typed confirmation, even with --yes. Define detailed subcommand flags during the corresponding phase.

## Mobile project cleanup (planned)
```
chalchi dev clean flutter --path .
chalchi dev clean react-native --path . --dry-run
chalchi dev clean android --path . --apply
chalchi dev clean ios --path . --apply
chalchi dev clean mobile --path . --dry-run
chalchi dev clean flutter --path . --artifacts-only --variant debug --apply
chalchi dev clean react-native --path . --include-release --apply
```
`--artifacts-only` restricts candidates to validated packaged outputs; `--variant debug` excludes release and unknown. `--include-release` expands the plan but requires separate explicit confirmation for release/unknown archives; `--yes` cannot bypass it. Unknown output locations are report-only unless separately validated. Preview never invokes build/clean tools or writes persistent state. Reject incompatible flags. See MOBILE_CLEANUP.md.
