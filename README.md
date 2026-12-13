# Chalchi Tools

A macOS-first command-line toolkit for developers. The owner accepted Phase 2 at `v0.2.1`. Phase 3 (Safe Copy, `v0.3.0`) is under development. The intended baseline is macOS 13 or newer. Linux and Windows are future targets.

The [Phase 1 verification report](docs/PHASE_1_REPORT.md) lists the local checks, limitations and acceptance evidence for CORE-01 through CORE-06.

The [Phase 2 report](docs/PHASE_2_REPORT.md) preserves the original NET-01 through NET-04 evidence. Its [acceptance addendum](docs/PHASE_2_REPORT.md#phase-2-acceptance) records the accepted revision and remote checks.

The [Block A report](docs/PHASE_3_BLOCK_A_REPORT.md) covers the read-only filesystem foundation and isolated experiments. Empirical validation awaits separate authorization. There is no `copy` command or approved write profile.

The [remediation addendum](docs/PHASE_3_BLOCK_A_REPORT.md#engineering-and-laboratory-remediation) records the ten audit findings. Image execution remains on hold pending ACL, device and driver evidence.

## Network utilities

Run these offline commands after building the CLI.

```sh
./chalchi network
./chalchi network ip
./chalchi network ip --local --lang es
./chalchi network interfaces --json
./chalchi network ip --interface lo0
```

Bare ip lists non-loopback addresses. Choose an exact name from the full inventory to inspect a single interface. macOS reports default route candidates separately for IPv4 and IPv6. Interface flags and routes cannot establish Internet connectivity.

**Privacy** · Only `./chalchi network ip --public` and `./chalchi network ip --all` send a request to ipify. The latter includes the complete inventory in the local output. The provider sees the egress IP, which may belong to a VPN, NAT or proxy. Protect stdout. A partial result exits 1 and retains the successful data. See [approved HTTPS endpoints and timeout](docs/CONFIGURATION.md) and [proxy policy](docs/SECURITY.md).

## Local development

Use Go 1.27.5 and run these commands from the repository root.

```sh
go build -o chalchi ./cmd/chalchi
./chalchi
./chalchi --help --lang es
./chalchi version
./chalchi version --json
./chalchi config validate
./chalchi config validate --config configs/default.yaml --json
go test ./...
```

Development builds identify themselves as `dev`. Help and version do not load settings. Validation reads a selected file or the per-user configuration. It never saves settings. No Phase 1 command needs network access, interactive input or elevated privileges.

Read the [CLI contract](docs/CLI_SPECIFICATION.md), [configuration rules](docs/CONFIGURATION.md), [security policy](docs/SECURITY.md) and [test strategy](docs/TESTING_STRATEGY.md). See [AGENTS.md](AGENTS.md), [architecture](docs/ARCHITECTURE.md), [roadmap](docs/ROADMAP.md) and [stories](docs/stories.md) before contributing.

Copy, advanced diagnostics, project and system cleanup, [mobile cleanup](docs/MOBILE_CLEANUP.md) and interactive navigation are future work. The four [historical scripts](scripts/legacy/README.md) are reference material only. Read the [static audit](docs/LEGACY_SCRIPTS_AUDIT.md) before migration. Never run them as application tests.

[MIT](LICENSE) © 2026 Ricardo Sánchez Arroyo.
