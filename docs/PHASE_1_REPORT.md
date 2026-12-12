# Phase 1 implementation and verification · v0.1.0

**12 December 2026** · Local working tree based on `3aec68f` · Pending owner acceptance

## 1. Executive summary

The read-only CLI foundation is implemented. All six CORE stories have local evidence. The macOS ARM64 build passed local checks. GitHub Actions is configured and has not run remotely. No release, commit, push, installer or later-phase operation was produced. The executable reports `dev` until a separate release decision.

## 2. Documentation changes

The [README](../README.md), [architecture](ARCHITECTURE.md), [CLI contract](CLI_SPECIFICATION.md), [configuration guide](CONFIGURATION.md) and [security policy](SECURITY.md) record the approved boundaries. [Stories](stories.md) now include CORE-03 through CORE-06. The [roadmap](ROADMAP.md) retains ten milestones and the dedicated mobile phase. The [legacy audit](LEGACY_SCRIPTS_AUDIT.md) retains its entire previous text, with supplemental findings appended. The copy delay remains experimental. No transfer or cleanup was run.

## 3. Implementation summary

Each invocation builds a new Cobra tree. Help and version skip settings discovery. Validation reads a bounded regular file, applies typed defaults and explicit overrides, and checks the full schema without activating future features. One adapter renders the machine or human result. A fixed structured debug event goes to stderr on successful requests at debug level. The entry point exits only after deferred signal cleanup.

## 4. Repository structure

| Location | Responsibility |
| --- | --- |
| `cmd/chalchi` | Entry, OS signal registration and isolated subprocess tests |
| `internal/cli` | Commands, flags, presentation, error codes and exit mapping |
| `internal/config` | Typed defaults, strict YAML input, validation and precedence |
| `internal/i18n` | English and Spanish catalogs |
| `internal/logging` | Allowlisted structured diagnostics |
| `configs` and `docs` | Reference settings, contracts, acceptance evidence and deferred decisions |
| `.github/workflows` | CI checks only |
| `scripts/legacy` | Read-only historical references |

## 5. Dependency and version decisions

The prior discovery run saw Go 1.27.4. The installed local toolchain was already **Go 1.27.5** before module initialization. The system installation was unchanged. CI pins that patch and the module declares `go 1.27.0`. Development caches and the scanner used isolated temporary storage. The local module files, Go requirements, licenses and vulnerability data were checked before initialization.

| Component | Version and license | Decision |
| --- | --- | --- |
| [Go](https://go.dev/doc/devel/release#go1.27.0) | 1.27.5 · [BSD-3-Clause](https://go.dev/LICENSE) | Native compiler, context, encoding/json, log/slog and tests. [macOS 13+](https://go.dev/doc/go1.26#darwin) is the intended baseline. |
| [Cobra](https://pkg.go.dev/github.com/spf13/cobra@v1.10.2) | v1.10.2 · Apache-2.0 | Command parsing only. Declares Go 1.15. |
| [go-yaml](https://pkg.go.dev/go.yaml.in/yaml/v4@v4.0.0) | v4.0.0 · Apache-2.0 with MIT portions under its [NOTICE](https://github.com/yaml/go-yaml/blob/v4.0.0/NOTICE) | One application YAML parser. Declares Go 1.18. |
| [pflag](https://pkg.go.dev/github.com/spf13/pflag@v1.0.9) and [mousetrap](https://github.com/inconshreveable/mousetrap/tree/v1.1.0) | v1.0.9 · BSD-3-Clause and v1.1.0 · Apache-2.0 respectively | Cobra transitives. The Windows Explorer pause and exit hook is disabled. |
| [govulncheck](https://pkg.go.dev/golang.org/x/vuln@v1.11.0/cmd/govulncheck) | v1.11.0 · BSD-3-Clause | Development and CI only. Declares Go 1.26.0. |
| [checkout](https://github.com/actions/checkout/releases/tag/v7.0.1) and [setup-go](https://github.com/actions/setup-go/releases/tag/v7.1.0) | v7.0.1 and v7.1.0 · [MIT](https://github.com/actions/checkout/blob/v7.0.1/LICENSE) and [MIT](https://github.com/actions/setup-go/blob/v7.1.0/LICENSE) | GitHub tag refs were resolved with `git ls-remote`. The [workflow](../.github/workflows/ci.yml) pins both full commit IDs. |

`go version -m` on the native binary showed Cobra, pflag and YAML v4. A YAML v3 **go.mod checksum** comes from Cobra's module graph. The application does not import a second YAML parser. Preserve all applicable notices before distribution. No TUI, configuration framework, platform module or release tool was added.

## 6. Available commands

```text
chalchi
chalchi --help
chalchi version
chalchi version --json
chalchi config validate
chalchi config validate --json
chalchi config validate --config PATH
```

Use `--lang en|es` and `--log-level debug|info|warn|error`. Validation also supports `CHALCHI_LANG` and `CHALCHI_LOG_LEVEL`. The file selection flag and JSON can be combined. See the [schemas and status table](CLI_SPECIFICATION.md).

## 7. CORE acceptance matrix

| Story | Local evidence | Result |
| --- | --- | --- |
| CORE-01 | `TestFreshHelpAndVersion`, `TestArgumentFailures`, `TestReadOnlyCLI` and compiled-binary checks cover deterministic discovery, invalid arguments, closed input and a broken user file. | Passed |
| CORE-02 | `TestReferenceDefaults`, `TestLoadPrecedence`, `TestStrictYAML`, `TestDurations` and `TestPolicy` cover schema parity, explicit zero, precedence and safety constraints. | Passed |
| CORE-03 | `TestCatalogs`, `TestJSON` and `TestValidationAndPrivacy` cover language selection, matching message keys, formatting and stable JSON. | Passed |
| CORE-04 | `TestValidationAndPrivacy`, `TestOnlyFixedDebugEvent` and `TestOutputFailure` cover synthetic private data, terminal controls, allowlisted fields and separate streams. | Passed |
| CORE-05 | `TestCancellation` and `TestUnixSignals` cover cancellation causes, deadlines and real signals sent only to a ready isolated helper. Both signal cases also passed five repeated runs. | Passed on macOS |
| CORE-06 | Clean formatting, verified modules, vet, builds, unit and integration tests, race detection, fuzzing and vulnerability checks. Workflow YAML and pinned action references checked locally. | Passed locally. Remote run pending |

## 8. Test results and executed commands

Local host was `darwin/arm64`. The following checks passed. In these commands `$PHASE1` represents an isolated build directory and `$GOPATH` the temporary development workspace. The Go module proxy was disabled during application testing.

```sh
gofmt -l .
go mod verify
go mod tidy -diff
go vet ./...
go build -o "$PHASE1/chalchi" ./cmd/chalchi
go test ./...
go test -race ./...
go test -count=1 -cover ./...
go test -count=5 ./cmd/chalchi -run '^TestUnixSignals$'
go test ./internal/config -run '^$' -fuzz '^FuzzConfig$' -fuzztime=15s -parallel=2
go test ./internal/config -run '^$' -fuzz '^FuzzConfig$' -fuzztime=10s -fuzzminimizetime=0s -parallel=2
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o "$PHASE1/chalchi-linux" ./cmd/chalchi
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o "$PHASE1/chalchi.exe" ./cmd/chalchi
"$GOPATH/bin/govulncheck" -show version -test ./...
git diff --check
```

- `gofmt` and module tidy produced no differences. Final statement coverage by package was 73.3% for the entry point, 98.9% for CLI, 94.6% for config and 100% each for i18n and logging. Coverage output from child processes was isolated outside the read-only fixtures.
- The final 15-second fuzz session completed 35,846 executions. A second 10-second session with minimization disabled completed 784,592 executions. Neither found a failing input. A separate manual case for a bare YAML tag led to a strictness fix and a regression test.
- Twelve independent invocations of the built binary returned their expected statuses and preserved the fixture snapshot. The subprocess suite also checks file hashes, modes and modification times under a read-only home. Tests used no real user configuration, service, SDK, external device or Docker resource.
- The final govulncheck source scan with tests reported no known vulnerabilities. The Go vulnerability database timestamp was 2026-12-11 21:51:05 UTC. This is a point-in-time result.
- The Windows AMD64 and Linux AMD64 cross-builds succeeded. The workflow requests macOS and Linux tests plus a Windows build. Its YAML was parsed locally. No GitHub runner result is claimed.

## 9. Security review

Every application path avoids persistence, external commands and network calls. Validation rejects ambiguous types, active-policy downgrades, unknown fields, extra documents, links and special files. Unix opens use no-follow and nonblocking flags. The reader compares file identity before reading and limits input to 64 KiB. The parser caps nesting at eight levels. Diagnostics omit file paths, raw errors and untrusted input. CI grants only repository read access and does not retain checkout credentials.

The four scripts and the legacy README were compared byte-for-byte with `HEAD`. The preceding text of the legacy audit was verified as an exact prefix. The tests never invoked the scripts.

## 10. Known limitations

- The native run covers one macOS ARM64 environment. The oldest intended macOS version, Intel Macs, native Linux and native Windows remain unverified.
- The read-only checks cannot freeze a file against concurrent changes, exclude all ancestor races or prevent OS access timestamps. Use trusted local paths. A path containing a symbolic link is refused, including system aliases.
- Handled interrupts and programmatic cancellation return 130. Unix termination returns 143. Other platforms request only interrupt notifications where supported. Cancellation is cooperative. Forced termination and blocked OS calls may prevent an immediate result.
- A generic configuration error protects private data but does not identify a failing field. Snapshot comparisons and a bounded fuzz run cannot prove absence of every possible failure.

## 11. Files created and modified

**Created** · 30 files, including this report.

- `go.mod`, `go.sum` and `.github/workflows/ci.yml`
- `cmd/chalchi/` — `main.go`, `main_test.go`, `signals_unix.go`, `signals_other.go`, `signals_unix_test.go`
- `internal/cli/` — `root.go`, `root_test.go`, `config.go`, `exit.go`, `output.go`
- `internal/config/` — `config.go`, `load.go`, `load_test.go`, `validate.go`, `validate_test.go`, `flags_unix.go`, `flags_other.go`, `fifo_unix_test.go`
- `internal/i18n/` — `catalog.go`, `catalog_test.go`, `en.go`, `es.go`
- `internal/logging/` — `logger.go`, `logger_test.go`
- `docs/` — `CONFIGURATION.md`, `DEFERRED.md`, `PHASE_1_REPORT.md`

**Modified** · 11 files.

- `README.md`, `CHANGELOG.md`, `configs/default.yaml`
- `docs/` — `ARCHITECTURE.md`, `CLI_SPECIFICATION.md`, `LEGACY_SCRIPTS_AUDIT.md`, `REQUIREMENTS.md`, `ROADMAP.md`, `SECURITY.md`, `TESTING_STRATEGY.md`, `stories.md`

## 12. Remaining owner decisions

Review the six CORE results and accept or revise Phase 1. Remote CI evidence requires a future authorized GitHub run. Provider choices, filesystem evidence, deletion approvals and distribution remain [deferred](DEFERRED.md). No later milestone has started.

## 13. Build and run locally

From the repository root with Go 1.27.5, use the following commands. The build creates only the ignored executable in the checkout. Go may retrieve dependencies or populate development caches.

```sh
go build -o chalchi ./cmd/chalchi
./chalchi --help
./chalchi version --json
./chalchi config validate --config configs/default.yaml --lang es
./chalchi config validate --config configs/default.yaml --json
go test ./...
```

## 14. Recommended commit message

`feat(cli): implement read-only Phase 1 core with strict YAML, bilingual output and CI`

No commit was made.

## Addendum · 12 December 2026

The owner subsequently validated and accepted the CLI core. Commit `566ff5a` is tagged `v0.1.0`. Both [run 49015429415](https://github.com/ChalchiRicardoSanchez/chalchi-tools/actions/runs/49015429415) and [run 49015806918](https://github.com/ChalchiRicardoSanchez/chalchi-tools/actions/runs/49015806918) passed the macOS and Ubuntu jobs and the Windows compilation job for that commit. This closes the remote CORE-06 evidence gap for Phase 1. The original pre-commit observations above are preserved.
