# Changelog

## Unreleased · v0.2.1

- Classify failed TCP TLS handshakes with the existing TLS error code. Keep cancellation, deadlines and certificate verification intact.
- Reject malformed proxy settings before dialing. Retain the Go proxy and exclusion rules for valid settings.
- Show an availability label per affected interface and emit one address diagnostic on stderr in English or Spanish.
- Add offline transport and CLI regression tests and a [remediation addendum](docs/PHASE_2_REPORT.md#v021-remediation-addendum). Owner acceptance is pending.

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
