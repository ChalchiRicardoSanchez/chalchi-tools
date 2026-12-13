# Phase 2 implementation and verification · v0.2.0

**12 December 2026 · Working tree based on `566ff5a` · Pending independent security review and explicit owner acceptance**

## 1. Executive summary

Network Utilities implements offline IPv4/IPv6 discovery and a single opt-in HTTPS lookup. All six packages passed local tests, race detection and vet on macOS ARM64 with Go 1.27.5. The Darwin adapter was tested with synthetic routing messages. No application test used the workstation's actual interfaces, routes, VPN, DNS or a live public IP service.

The development binary reports `dev`. No commit, push, tag, release, installer or subsequent milestone was produced. **Remote CI for this working tree is pending.**

## 2. Documentation

- The [Phase 1 addendum](PHASE_1_REPORT.md#addendum--12-december-2026) records subsequent owner validation, the v0.1.0 tag and successful GitHub Actions jobs for that commit. The original report remains intact.
- The [changelog](../CHANGELOG.md) separates tagged v0.1.0 from unreleased v0.2.0. The [README](../README.md) includes local examples and a privacy notice.
- The [CLI](CLI_SPECIFICATION.md), [configuration](CONFIGURATION.md), [security](SECURITY.md), [architecture](ARCHITECTURE.md), [testing](TESTING_STRATEGY.md), [stories](stories.md) and [pending decisions](DEFERRED.md) describe the implemented boundaries. All ten roadmap milestones and the four historical scripts were preserved.

## 3. Implementation and repository structure

| Location | Responsibilities |
| --- | --- |
| `cmd/chalchi` | Existing process exit and signal handling, expanded isolated subprocess checks |
| `internal/cli` | Fresh Cobra tree, argument checks before I/O, typed settings, output, diagnostics and exit selection |
| `internal/network` | Context-aware operations, address normalization, route selection, Darwin kernel adapter and bounded HTTPS |
| `internal/config` and `configs` | Schema 1 with strict optional provider and existing positive timeout |
| `internal/i18n` and `internal/logging` | Bilingual catalogs and the existing fixed success event on stderr |
| `.github/workflows` | Existing macOS and Ubuntu tests and Windows build, plus bounded public response fuzzing |

The CLI passes typed options to the network engine. Local and public operations can succeed independently. A local failure does not suppress an authorized public lookup unless the parent was cancelled. An address-read failure retains other data. Missing, ambiguous and unsupported routes are valid observations. Unknown operational errors now map to `operation_failed` rather than a configuration read failure.

## 4. Dependency review

- Go 1.27.5, module language version 1.27.0, Cobra v1.10.2 and YAML v4.0.0 remain unchanged. No system-wide Go changes.
- Before incorporation, a disposable module resolved [golang.org/x/net v0.65.0](https://pkg.go.dev/golang.org/x/net/route@v0.65.0), checked its Go 1.26.0 requirement, BSD-3-Clause license, module checksums, dependency graph and reachable vulnerabilities. Only the Darwin adapter imports `route`. It avoids parsing shell output or using the deprecated syscall routing parser.
- The upstream module declares x/crypto v0.61.0, x/sys v0.51.0, x/term v0.49.0 and x/text v0.45.0. On Darwin, `go list -deps` showed no other third-party package below route. Tidy required checksums for [x/sys v0.51.0](https://pkg.go.dev/golang.org/x/sys@v0.51.0) through route's own tests. Its Go 1.26.0 requirement and license were checked separately. The test-inclusive dependency scan passed. The native binary module list included x/net and excluded x/sys.
- Preserve applicable third-party notices before distribution. Development dependencies and govulncheck used temporary caches. Dependency retrieval and vulnerability database access were separate from offline application tests.

## 5. Usage

Build from the repository root. The following operations stay local.

```sh
go build -o chalchi ./cmd/chalchi
./chalchi network
./chalchi network ip
./chalchi network ip --local --lang es
./chalchi network interfaces --json
./chalchi network ip --interface lo0
./chalchi config validate --config configs/default.yaml --json
```

Bare ip excludes loopback. Select an exact interface name to include its loopback addresses. The inventory includes interfaces without addresses. The following two commands explicitly authorize contact with ipify and display sensitive results.

```sh
./chalchi network ip --public
./chalchi network ip --all --config configs/default.yaml --json
```

Configure `network.public_ip_provider` and `network.timeout` exclusively through YAML. Existing schema 1 files inherit omitted defaults. The default `https://api64.ipify.org` returns one IPv4 or IPv6. `https://api.ipify.org` requests IPv4 and `https://api6.ipify.org` requests IPv6. Availability depends on the selected path and provider. See [ipify API usage](https://www.ipify.org/).

| Outcome | JSON status | Exit |
| --- | --- | --- |
| All requested data obtained | ok | 0 |
| Successful data plus one or more operational failures | partial, with errors by operation | 1 |
| No section succeeded, output failed or configuration could not be read | error if deliverable | 1 |
| Invalid usage or settings | error when JSON was selected | 2 |
| Parent cancellation, deadline or SIGINT | error, interrupted | 130 |
| Unix SIGTERM | error, terminated | 143 |

An internal lookup timeout is an operational failure, distinct from the parent deadline. Invalid syntax before JSON selection can yield only a diagnostic.

## 6. NET acceptance evidence

All rows describe local verification. Formal acceptance is pending.

| Story | Local tests and result |
| --- | --- |
| NET-01 | Passed. TestOfflineInventory, TestScopeBoundaries, TestAddressNormalization and TestNoOutbound cover dual and single families, mapped addresses, zones, duplicates, missing en0, loopback, empty lists and zero HTTP on local and invalid calls. |
| NET-02 | Passed. TestNetworkSettings, TestNetworkSelectionAndSignals, TestTimeoutAndCancellation, TestBodyDeadline, TestNetworkResultsAndPrivacy and TestNetworkOutputBoundaries cover authorization, configuration, deadlines through body reads, parent cancellation, both partial directions and total failure. |
| NET-03 | Passed on Darwin fixtures. TestRoutes, TestDarwinRIB, TestOfflineInventory and TestNetworkContract cover virtual and point-to-point interfaces, per-family general and scoped candidates, ambiguous and unavailable states, ignored /1 routes, address-read failures and exact interface selection. The non-Darwin adapter test was cross-compiled only. |
| NET-04 | Passed. TestPublicParser, TestPublicTransport, TestPublicFailures, TestProxyPolicy, TestNetworkResultsAndPrivacy and FuzzPublicIP cover strict families, redirects, transport and TLS errors, proxy selection, failed proxy dial, compression, malformed and oversized bodies, closure and diagnostic redaction. |

## 7. CORE regression evidence

| Story | Result |
| --- | --- |
| CORE-01 | Help, version, invalid arguments and read-only subprocess snapshots passed. Two old assertions now recognize the real network commands while excluding later modules. |
| CORE-02 | Strict YAML, duration and policy validation, precedence, full reference parity, symlink and FIFO checks and compatibility with previous settings passed. |
| CORE-03 | Catalog parity, English and Spanish output and deterministic language-independent JSON passed. |
| CORE-04 | Fixed debug event, redacted diagnostics, escaped control characters and output failure checks passed. |
| CORE-05 | Programmatic cancellation and isolated Unix signal helpers passed, including five repeated signal runs. Injected cancellation during public lookup discarded prior success. |
| CORE-06 | Local format, modules, vet, builds, tests, race, fuzz and scan passed. The remote matrix remains unverified for v0.2.0. |

## 8. Reproducible verification

Run from the module root using Go 1.27.5. Prepare dependency caches first. The commands assume govulncheck v1.11.0 is available under GOPATH/bin. The disposable output path is illustrative. The original run used a separate temporary workspace and populated caches.

```sh
export GOTOOLCHAIN=local
P2=$(mktemp -d)
go mod download
go mod verify
go mod tidy -diff
(
  export GOPROXY=off
  gofmt -l .
  go vet ./...
  go test -count=1 ./...
  go test -count=1 -cover ./...
  go test -count=1 -race ./...
  go test -race -shuffle=on -count=3 ./internal/network ./internal/cli
  go test -count=5 ./cmd/chalchi -run '^TestUnixSignals$'
  go test ./internal/config -run '^$' -fuzz '^FuzzConfig$' -fuzztime=15s -parallel=2
  go test ./internal/network -run '^$' -fuzz '^FuzzPublicIP$' -fuzztime=15s -parallel=2
  go build -o "$P2/chalchi" ./cmd/chalchi
  go version -m "$P2/chalchi"
  GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -o "$P2/chalchi-darwin" ./cmd/chalchi
  GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o "$P2/chalchi-linux" ./cmd/chalchi
  GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o "$P2/chalchi-windows" ./cmd/chalchi
  GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go test -c -o "$P2/network-linux.test" ./internal/network
)
"$(go env GOPATH)/bin/govulncheck" -show version -test ./...
git diff --check
git diff --exit-code 566ff5a -- scripts/legacy docs/ROADMAP.md
```

| Check | Observed result |
| --- | --- |
| Format, module verification, tidy diff, vet, Git whitespace and protected file comparison | Passed, no formatting or module drift |
| Test suite | 36 top-level tests on Darwin across six packages, plus both fuzz seed suites. All passed |
| Statement coverage | cmd 73.3%, cli 96.0%, config 94.6%, i18n 100%, logging 100%, network 88.7% |
| Race and additional shuffled repetitions | Passed |
| Final bounded fuzz runs | Config 323,489 executions, public IP 627,968 executions. No failing inputs |
| Binaries | Native Darwin ARM64 build passed. Spanish network help and reference JSON validation passed with an isolated HOME. Darwin, Linux and Windows AMD64 cross-builds and Linux network test compilation passed |
| Vulnerability scan | No known reachable vulnerabilities reported with tests. Database timestamp 2026-12-11 21:51:05 UTC. Point-in-time result |

## 9. Security, privacy and limitations

- The [security policy](SECURITY.md) records the conservative IP classifier and privacy model. The exact provider allowlist is checked at settings and request boundaries. The dedicated transport retains TLS certificate and hostname validation. It uses [Go proxy selection](https://pkg.go.dev/net/http#ProxyFromEnvironment), disables automatic decompression and connection reuse, and performs one RoundTrip with no redirect following or application retry. The five-second default covers connection through body reading. A 129th byte detects overflow.
- The provider can observe the egress IP. NAT, VPN and proxies affect it. stdout is sensitive. No application history, address cache or network log is written. The caller controls redirection and terminal capture. Service availability and retention are external.
- macOS 13+ is the intended target. Only macOS ARM64 ran the suite. Intel macOS, the oldest supported release, Linux and Windows need native evidence. Other platforms return unsupported routes. Route snapshots can change during enumeration. Interface names, flags and default routes do not prove Internet connectivity. Specific destinations may follow other routes.
- Synthetic tests do not verify live provider availability, real proxy infrastructure, OS-specific VPN behavior or real kernel state. Context cancellation is cooperative for OS calls. Static special-purpose prefixes require periodic review. Fuzzing and vulnerability scans cannot prove security. Independent review remains outstanding.

## 10. File inventory

**Created**

- `docs/PHASE_2_REPORT.md`
- `internal/cli/` — network.go, network_output.go, network_test.go
- `internal/network/` — address.go, address_test.go, errors.go, local.go, local_test.go, network.go, public.go, public_test.go, routes.go, routes_darwin.go, routes_darwin_test.go, routes_other.go, routes_other_test.go, types.go

**Modified**

- README.md, CHANGELOG.md, go.mod, go.sum, .github/workflows/ci.yml, configs/default.yaml, cmd/chalchi/main_test.go
- `docs/` — ARCHITECTURE.md, CLI_SPECIFICATION.md, CONFIGURATION.md, DEFERRED.md, PHASE_1_REPORT.md, SECURITY.md, TESTING_STRATEGY.md, stories.md
- `internal/cli/` — config.go, exit.go, output.go, root.go, root_test.go
- `internal/config/` — config.go, validate.go, validate_test.go
- `internal/i18n/` — en.go, es.go

## 11. Owner validation checklist

- [ ] Build locally. Check root and network help in both languages and verify `version --json` still reports dev.
- [ ] Validate the reference and a previous schema 1 file. Confirm a provider with an extra path is rejected with exit 2.
- [ ] With networking disconnected, compare bare ip and --local. Inspect the full inventory, select an existing name and check a missing name returns exit 1.
- [ ] On macOS, check per-family routes with and without a VPN when available. Confirm a scoped route never becomes a general candidate solely by name.
- [ ] Check `network ip --local --public` fails with exit 2. If willing to share the egress IP with ipify, try the explicit public and combined examples privately. Confirm one address per lookup and no sensitive data on stderr.
- [ ] With an intentionally unreachable test proxy and no proxy exclusions, check --all retains local results, reports partial and exits 1. Restore the test environment after the check.
- [ ] Check interrupts, review the remaining platform limitations and record independent security review and owner acceptance separately. Check remote CI on the eventual submitted revision.

## 12. Recommended commit message

`feat(network): add offline IP inventory, macOS default routes and opt-in HTTPS public IP lookup`

---

## v0.2.1 remediation addendum

**12 December 2026 · Unreleased working tree · Ready for owner review**

### Decision and scope

The original report above describes the implementation before review. The owner subsequently reported manual validation of the available commands. The independent review of **v0.2.0** at `b792e70` on 12 December 2026 recommended **APPROVE WITH CONDITIONS**. The historical [Actions run 49028325836](https://github.com/ChalchiRicardoSanchez/chalchi-tools/actions/runs/49028325836) and [run 49028354547](https://github.com/ChalchiRicardoSanchez/chalchi-tools/actions/runs/49028354547) passed for that revision. Their results apply only to the original revision.

This patch addresses the two Medium and three Low findings. Local verification passed. **Remote CI for the patch and formal owner acceptance remain pending.** The development binary still reports `dev`. No commit, tag change, push, release or Phase 3 work is part of this patch.

### Findings, root causes and evidence

| Finding | Cause and observed behavior on v0.2.0 | Correction and local result |
| --- | --- | --- |
| M-01 · Medium | The transport recognized a few exported TLS error types. Real TCP fatal alerts 40 and 70 and incompatible protocol versions produced `public_ip_request_failed`. | A request-scoped atomic flag records failed [TLSHandshakeDone](https://pkg.go.dev/net/http/httptrace#ClientTrace) events, including failures without an exported error type. All three now produce `public_ip_tls_error`. Typed checks remain for transports without tracing. |
| M-02 · Medium | Checking scheme and hostname left URL suffixes and some invalid ports unchecked. A proxy URL with a path, query and fragment, its bare equivalent and a port of 65536 each reached the test dialer once. | Validate the entire [proxy setting](SECURITY.md#proxy-syntax-in-v021) before Go selects the route. All three now produce `public_ip_request_failed` with zero dial attempts. No direct retry. |
| L-01 · Low | Human output reused the general address error for each affected interface, duplicating the stderr diagnostic in both languages. | A localized availability label appears under each affected interface. The command reports one address diagnostic on stderr, retains good addresses and returns 1. JSON retains `address_error`, `errors` and `partial`. |
| L-02 · Low | The implementation snapshot predated the tag, manual validation and independent review. Current documentation still described that earlier state. | Preserve the original report byte-for-byte above this addendum. The README, changelog and decision record now distinguish the reviewed tag from the pending patch. |
| L-03 · Low | Mock round trips could not exercise real TCP alerts, TLS negotiation, proxy CONNECT responses or Go's process-wide proxy cache. | Add loopback TCP/TLS fixtures, an HTTPS proxy, subprocesses with controlled proxy variables and virtual-time HTTPS waits. All passed, including race detection. |

### Regression evidence

The following command ran with the new regression tests and unchanged production code before either Medium correction. It exited 1 with the failures above, including both English and Spanish human output checks. Invalid TLS records, untrusted certificates, hostname mismatches and HTTP 503 after a valid handshake already had the expected codes. Running the same command after the fixes exited 0.

```sh
go test -v -count=1 -run '^(TestTCPHandshakeFailures|TestTLSVerification|TestProxyEnvironment|TestAddressDiagnostics)$' ./internal/network ./internal/cli
```

- `TestTCPHandshakeFailures` reads a TLS ClientHello on loopback before returning an invalid record or a fatal alert. `TestTLSVerification` uses isolated roots, hostnames and TLS version ranges. An HTTP 503 after successful TLS still yields `public_ip_http_error`.
- `TestTransportWaits` uses the standard transport, in-memory HTTPS and a virtual clock. It verifies cancellation and timeout separately during the handshake, while waiting for headers and during an incomplete body. A simultaneous handshake failure and deadline also yields `public_ip_timeout`. Parent cancellation discards the report.
- `TestProxySyntax` accepts 14 examples and rejects 52. All 52 reached the production proxy hook with zero dials. `TestProxyEnvironment` isolates 17 cases in fresh processes, including uppercase and lowercase variables, precedence, exclusions, credentials, bracketed IPv6 and supported schemes. Its dialer records the intended target and stops before DNS or connection.
- `TestProxyAuthenticationAndRedaction` verifies exactly one CONNECT and no fallback after HTTPS proxy rejection with HTTP 407. A separate proxy hostname mismatch stops before CONNECT. Exact debug-mode JSON and stderr assertions exclude URLs, credentials, server responses and raw TLS errors.
- `TestAddressDiagnostics` checks stdout and stderr separately in both languages for one or multiple failures, successful neighboring addresses and stable partial JSON.

### Verification on macOS ARM64

Go 1.27.5, local toolchain and cached modules. The application tests ran with `GOPROXY=off`. Only the vulnerability scanner needed external database access. The commands in section 8 apply with five shuffled repetitions and the comparison baseline changed to `v0.2.0`.

| Check | Actual result |
| --- | --- |
| `gofmt -l .`, `go mod verify`, `go mod tidy -diff`, `go vet ./...` | Passed. No formatting or module changes required. |
| `go test -count=1 ./...` and an additional JSON event run | Six packages passed. 43 top-level tests, two fuzz seed suites, zero failures or skips on this host. |
| `go test -count=1 -cover ./...` | Statement coverage by package was cmd/chalchi 73.3%, cli 96.0%, config 94.6%, i18n 100%, logging 100%, network **91.0%** (previously 88.7%). |
| `go test -count=1 -race ./...` and `go test -race -shuffle=on -count=5 ./internal/network ./internal/cli` | Passed. No races reported. |
| `go test -count=5 ./cmd/chalchi -run '^TestUnixSignals$'` | Passed all five repetitions. SIGINT and Unix SIGTERM retain exits 130 and 143. |
| `FuzzConfig` and `FuzzPublicIP` with `-fuzztime=15s -parallel=2` | Final runs passed with 99,810 and 496,646 executions respectively. No failing inputs. |
| Builds and smoke checks | Native Darwin ARM64 binary passed version JSON, reference configuration JSON and English/Spanish network help with isolated HOME. Darwin, Linux and Windows AMD64 builds passed. Linux AMD64 network test binary compiled. |
| `govulncheck -show version -test ./...` | v1.11.0 reported no vulnerabilities. Database updated 2026-12-11 21:51:05 UTC. |
| Git and preservation | `git diff --check` passed. The four legacy shell scripts match the tagged blobs byte-for-byte. The first 13,920 bytes of this report match the original. The roadmap, default YAML, go.mod and go.sum are unchanged. |

During test development an unused import initially prevented the network tests from compiling. Removing it allowed the pre-fix reproduction above. A separate results-counting command failed after a successful Go run. Parsing the Go JSON events directly confirmed the totals. The final suite passed. No required local check remains unavailable.

### Acceptance and security assessment

| Story | Local result and evidence |
| --- | --- |
| CORE-01 | Pass. Read-only subprocess checks, help, version and argument handling. |
| CORE-02 | Pass. Strict YAML, precedence, duration, policy, path and reference settings tests and bounded configuration fuzzing. |
| CORE-03 | Pass. Catalog parity, bilingual diagnostics and stable JSON keys and codes. |
| CORE-04 | Pass. Fixed debug event, escaped names, output errors and redaction of real proxy and TLS failures. |
| CORE-05 | Pass. Programmatic cancellation, blocked transport waits and repeated Unix signals. |
| CORE-06 | Pass locally. Reproducible gates and cross-builds passed. Remote checks await submission. |
| NET-01 | Pass. Synthetic IPv4/IPv6 inventory, normalization, classification and zero unauthorized transport calls in `TestNoOutbound`. |
| NET-02 | Pass. Explicit authorization, YAML selection, bounded waits, partial results and cancellation precedence. |
| NET-03 | Pass on Darwin fixtures. Exact filtering, virtual interfaces, routes by family and address-read failures. Non-Darwin adapter compiled only. |
| NET-04 | Pass. Verified TLS, strict proxy syntax, no fallback, fixed diagnostics, response bounds, classification, redirect refusal and fuzzing. |

The CLI still authorizes public access only through enabled `--public` or `--all`. No application test contacted a live provider. Call counters measured zero unauthorized transport calls and zero dial attempts for rejected proxy settings. These assertions cover the tested paths. They do not constitute a system-wide packet capture.

The engine retains the three exact HTTPS endpoints, normal certificate and hostname verification and one round trip. The trace records one bit per request, without matching or storing raw errors. The proxy check precedes Go's exclusion rules, so a malformed selected proxy fails even when an exclusion would match. No new dependency, persistence, CLI option, configuration key, JSON schema change, exit code or platform was introduced.

### Files in the patch

- Created `internal/network/proxy.go`, `internal/network/proxy_test.go` and `internal/network/transport_test.go`.
- Modified `internal/network/public.go`, `internal/cli/network_output.go`, `internal/cli/network_test.go`, `internal/i18n/en.go` and `internal/i18n/es.go`.
- Updated `README.md`, `CHANGELOG.md` and the following files under `docs/` — `CLI_SPECIFICATION.md`, `CONFIGURATION.md`, `DEFERRED.md`, `SECURITY.md`, `TESTING_STRATEGY.md` and this append-only update to `PHASE_2_REPORT.md`.

### Remaining limitations and owner checklist

Native runtime evidence is limited to the current macOS ARM64 host. Cross-builds do not establish runtime support. Loopback and in-memory fixtures do not establish live provider availability, VPN routing, real proxy compatibility or reachability. Go snapshots proxy settings within the process. Use a fresh process when changing them. Requested stdout remains sensitive. Fuzzing is bounded and vulnerability results reflect the database at scan time.

- [ ] Review the diff against `b792e70`, including the three new files, and confirm the [proxy syntax](SECURITY.md#proxy-syntax-in-v021) fits the intended deployment.
- [ ] Build locally and compare `network ip` and `network ip --local` offline. Check `network interfaces --json` privately and confirm bilingual help and schema 1.
- [ ] Run the regression command above and `go test -count=1 -v -run '^(TestProxySyntax|TestProxyAuthenticationAndRedaction|TestTransportWaits|TestNoOutbound)$' ./internal/network ./internal/cli`. Verify fixed diagnostics, retained good data, blocked malformed settings and cancellation without sharing a live egress IP.
- [ ] Review the limitations and verify the CI matrix on the eventual submitted revision. Record the owner's explicit Phase 2 acceptance decision separately.

**Recommended commit message** — `fix(network): classify TLS handshakes, validate proxies and deduplicate address diagnostics`

## Phase 2 acceptance

The owner accepted `v0.2.1` at `d290184b33c75241154bcf3af05fc0b8839eef9e0ae96b6ee95f52fa68648928`. This closes M-01, M-02 and L-01 through L-03 after the conditional v0.2.0 review. The [main run 49040780005](https://github.com/ChalchiRicardoSanchez/chalchi-tools/actions/runs/49040780005) and [tag run 49040877524](https://github.com/ChalchiRicardoSanchez/chalchi-tools/actions/runs/49040877524) succeeded at that revision, including macOS, Ubuntu and Windows compilation. The pending checklist above records the earlier state. This evidence covers Phase 2 only.
