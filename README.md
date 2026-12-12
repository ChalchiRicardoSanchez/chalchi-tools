# Chalchi Tools

A macOS-first command-line toolkit for developers. The v0.1.0 scope is a read-only CLI foundation. The intended baseline is macOS 13 or newer. Linux and Windows are future targets.

The [Phase 1 verification report](docs/PHASE_1_REPORT.md) lists the local checks, limitations and acceptance evidence for CORE-01 through CORE-06.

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

Copy, diagnostics, network utilities, project and system cleanup, [mobile cleanup](docs/MOBILE_CLEANUP.md) and interactive navigation are future work. The four [historical scripts](scripts/legacy/README.md) are reference material only. Read the [static audit](docs/LEGACY_SCRIPTS_AUDIT.md) before migration. Never run them as application tests.

[MIT](LICENSE) © 2026 Ricardo Sánchez Arroyo.
