# Requirements
- Safe Copy: multiple source directories, explicit destination, preserve relative paths and source folder names, sequential copying, SHA-256, temporary file on destination, no automatic overwrite, retry creation/copy/publish, resume by content comparison, preserve modification time, report failures and pending files, cancellation, detect destination changes, dry-run and read-only verification. Skip .DS_Store and AppleDouble by default; disclose metadata not preserved. Default delay 250ms is experimental; allow zero. Three retries after initial attempt, exponential backoff 1/2/4s. Stop after three consecutive failed files. Never delete originals.
- Developer cleanup: identify actual .NET projects before proposing bin/obj deletion. Preview paths and estimated size, require explicit apply and confirmation, report results. Add ecosystem-specific rules later.
- System cleanup: preserve the audited menu capabilities; safe preview and opt-in for each target, immutable dry-run, active-version protection, separate high-risk Docker volume consent, explicit legacy configuration import and accurate operation reports.
- Network: local IPv4/IPv6 and named interfaces offline by default; optional explicit HTTPS public IP lookup with timeout, validation and clear errors. Support route/interface selection without assuming en0.
- System info: read-only capabilities; unsupported platforms fail clearly.
- Shared: structured logs, human/JSON output where useful, stable exit statuses, config precedence, cancellation, no secret leakage, English/Spanish UI.

Mobile cleanup: inspect validated Flutter, React Native, Android and iOS projects; enumerate generated build artifacts and APK/AAB/IPA outputs, distinguish debug/release/unknown, preview by default, require explicit apply, protect release and unknown archives by default, preserve source/config/signing files and dependencies. See MOBILE_CLEANUP.md.

## Approved constraints

- The read-only [CLI](CLI_SPECIFICATION.md) uses [schema 1](CONFIGURATION.md), immutable built-in defaults, explicit precedence and separate signal statuses. Begin localization, structured diagnostics, redaction and isolated tests in Phase 1.
- Safe Copy must validate every source and target relationship, filesystem capabilities and file identities. Use file-level resume, throughput and ETA when measurable, structured per-item outcomes and integrity records. Distinguish uncertain publication from failure. Revalidate after waits. Compare experimental 250ms pacing with zero and 1s on disposable volumes, including verification after remount. Immediate SHA-256 agreement does not guarantee persistence.
- Developer scans support multiple projects, explicit exclusions, protected descendants and deduplicated estimates. Never infer generated content solely from a directory name.
- Local network discovery never makes outbound requests. Explicit public requests require a configured HTTPS provider, bounded time and response size, validation, privacy disclosure and no silent fallback.
- Later diagnostics cover storage, external volumes, CPU, memory, hardware and network capabilities. Distinguish unavailable information from zero. See [deferred decisions](DEFERRED.md).
