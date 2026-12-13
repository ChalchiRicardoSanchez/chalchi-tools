# Changelog

## Unreleased · v0.3.0 under development

- Add internal read-only Darwin filesystem observations, capability decoding, preflight policy and private tests. Keep the [disposable-image laboratory](docs/PHASE_3_LAB.md) disabled. The public CLI and schema 1 remain unchanged.
- Record the [Safe Copy contract](docs/SAFE_COPY.md) and extend build coverage for cgo-disabled Darwin and unsupported platforms.
- Distinguish ACL evidence, revalidate relative ancestors and check each publication result against its candidate. Strengthen the disabled laboratory's isolation and recovery checks. See the [remediation report](docs/PHASE_3_BLOCK_A_REPORT.md#engineering-and-laboratory-remediation).

## v0.2.1 · 2026-12-12

- Classify failed TCP TLS handshakes with the existing TLS error code. Keep cancellation, deadlines and certificate verification intact.
- Reject malformed proxy settings before dialing. Retain the Go proxy and exclusion rules for valid settings.
- Show an availability label per affected interface and emit one address diagnostic on stderr in English or Spanish.
- Add offline transport and CLI regression tests and a [remediation addendum](docs/PHASE_2_REPORT.md#v021-remediation-addendum). The owner accepted Phase 2 after remediation. See [acceptance evidence](docs/PHASE_2_REPORT.md#phase-2-acceptance).

## v0.2.0 · 2026-12-12

- Add offline network inventory, per-family default routes on macOS and explicit HTTPS public IP lookup with bilingual output and partial results.
- Extend schema 1 with an optional allowlisted provider. Keep the five-second timeout.

## v0.1.0 · 2026-12-12

- Add read-only help, version and strict configuration validation with English and Spanish messages, JSON, safe diagnostics and distinct interrupt and termination statuses.
- Establish isolated tests and pinned CI checks. Record the approved MIT license, architecture and deferred decisions. Preserve all historical scripts.

## Starter history
- Initial planning and two legacy references. No Go implementation yet.

- Added original mac-cleanup v2.0 and myip references, completed static audit, and expanded network and system-cleanup acceptance criteria. No Go implementation yet.

## Starter v3 (documentation only)
- Added dedicated mobile cleanup phase, specification, CLI options, safety rules and acceptance tests. Preserved all four legacy scripts unchanged.
