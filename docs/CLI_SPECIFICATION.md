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

## Future commands

```
chalchi copy --dest /path/dest /path/source1 /path/source2
chalchi copy --delay 250ms --retries 3 --dest /path/dest /path/source
chalchi copy --delay 0 --dest /path/dest /path/source
chalchi copy --verify-only --dest /path/dest /path/source
chalchi copy --dry-run --dest /path/dest /path/source
chalchi dev scan --path .
chalchi dev clean dotnet --path . --dry-run
chalchi dev clean dotnet --path . --apply
chalchi dev clean dotnet --path . --apply --yes
chalchi network ip --local
chalchi network ip --public
chalchi cleanup --dry-run
chalchi system info
```
Cleanup defaults to preview; --apply is required for writes and --yes only bypasses confirmation, not validation. Copy requires confirmation unless explicit --yes, never overwrites different files. --verify-only and --dry-run do not write to target; reject incompatible options. Use the exit contract above. Conflicts and uncertain outcomes are operational failures. Bare chalchi opens interactive menu when TUI exists; otherwise help. Noninteractive invocations never hang waiting for input. These are planned interfaces, not existing commands.

Additional proposed commands (not implemented):
```
chalchi network ip --all
chalchi network ip --interface en0
chalchi network interfaces
chalchi cleanup xcode --dry-run
chalchi cleanup android --dry-run
chalchi cleanup docker --dry-run
chalchi cleanup history
chalchi cleanup report
```
--all explicitly includes public lookup; --interface is local-only. Cleanup --dry-run cannot be disabled interactively. Report export is an explicit local write; strict preview does not create persistent state. Docker volume removal requires separate typed confirmation, even with --yes. Define detailed subcommand flags during the corresponding phase.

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
