# Architecture

Chalchi Tools is a modular monolith. The first milestone provides a process boundary and configuration validation. Keep dependencies directed from adapters toward operations.

- `cmd/chalchi` owns signal registration, cancellation and the only process exit. Return through normal control flow before exiting.
- `internal/cli` builds a fresh Cobra tree for each invocation, parses flags, passes a context and renders the result once. It keeps human output, JSON, diagnostics and exit codes separate.
- `internal/config` owns typed defaults, YAML validation and merging. Defaults, user settings, allowlisted environment and explicit flags have increasing priority. Preserve zero values. See [configuration](CONFIGURATION.md).
- `internal/i18n` owns matching English and Spanish catalogs. Machine keys and error codes are language independent. `internal/logging` restricts structured slog diagnostics to known safe fields on stderr.

Future engines under `internal/{developer,cleanup,system}` and the future Safe Copy engine accept contexts, typed options and optional progress callbacks. They return reports and typed errors with stable reasons. Keep all business logic free of Cobra, Bubble Tea, terminal output and prompts. The future TUI calls the same operations. Prefer concrete functions, with small consumer-owned interfaces only where an actual I/O boundary or failure test needs substitution.

Use OS-specific adapters for route discovery, identity, containment and exclusive publication when needed. An unsupported guarantee blocks the affected write. Initial transfers use one writer, validated source-to-destination mappings and configurable pacing. Keep project planning separate from system tool operations.

Mobile detectors live alongside .NET rules in the developer engine. Record candidate, owner, platform, variant, classification evidence, protection reason, identity and estimated bytes. Deduplicate overlapping Flutter, React Native and native project detections. Protect descendants before selecting any parent.

## Phase 2

The CLI validates invocation flags and loads typed settings once. The network engine accepts options and context, returns typed local/public results and fixed failure reasons, and does no rendering. Inject only interface enumeration, address reads, route reads and HTTP transport for deterministic tests. Address normalization and route selection are pure. The Darwin adapter reads the kernel routing table with x/net/route. Other targets return unsupported. The CLI owns schema versioning, localization, diagnostics and status mapping.

## Phase 3 foundation

`internal/safecopy` is independent of the command tree. Darwin adapters collect descriptor-based observations. The pure decoder and selector cannot perform I/O. Only tests exercise publication primitives. Build constraints separate native cgo queries, a conservative Darwin fallback and unsupported targets. The [contract](SAFE_COPY.md) defines future boundaries. No evidence catalog, inventory, transfer engine or CLI integration ships in Block A.

Block A now retains the full relative inspection chain and classifies absolute roots separately from observed descendants. ACL decoding is pure and independent of the volume capability mask. The only cgo call remains `fgetattrlist`. The laboratory plist parser, virtual topology checks, isolation policy, resource tracker and mutation callbacks exist only in test files. Only the explicitly tagged Darwin cgo test invokes the image tools. See the [remediation addendum](PHASE_3_BLOCK_A_REPORT.md#engineering-and-laboratory-remediation).
