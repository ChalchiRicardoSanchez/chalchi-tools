# User stories and acceptance criteria
- CORE-01: As a user I can run help/version. AC: deterministic output, invalid flags exit 2, no side effects.
- CORE-02: I can override config. AC: flags override env/user/default; invalid durations rejected; zero accepted.
- CORE-03: I can use English or Spanish. AC: both catalogs cover help and errors, JSON keys and codes stay identical across languages.
- CORE-04: I can diagnose errors privately. AC: allowlisted structured diagnostics on stderr, no paths, secrets, IP addresses, raw values or terminal controls in errors or logs.
- CORE-05: I can interrupt a command. AC: programmatic cancellation and SIGINT return 130, Unix SIGTERM returns 143, no success on observed cancellation, cleanup precedes exit.
- CORE-06: I can reproduce verification. AC: isolated tests, strict parser fuzzing, pinned least-privilege CI, macOS/Linux checks and separate Windows compilation, no external service in application tests.
- NET-01: Inspect local IP offline. AC: enumerate synthetic IPv4/IPv6 addresses by interface, normalize mapped and scoped addresses, classify boundaries and exclude loopback by default. No HTTP, DNS or connectivity probe.
- NET-02: Request one public address. AC: require --public or --all, use the YAML provider and timeout, distinguish cancellation, preserve successful sections on partial failures and return exit 1.
- COPY-01: I can copy two roots. AC: preserve names and relative paths, sequential copy, SHA-256 matches, originals intact.
- COPY-02: I can resume. AC: identical files skipped without delay, conflicts untouched, counts accurate.
- COPY-03: I can recover transient errors. AC: injected create/write/publish failures retry with 1/2/4s waits, stop after three consecutive failed files.
- COPY-04: I can verify or preview. AC: no target writes, missing/different files reported and nonzero verification status.
- COPY-05: I can cancel safely. AC: cleanup only owned temporary files if mount identity still matches, report pending files, exit 130 on SIGINT or 143 on Unix SIGTERM.
- DEV-01: I can scan .NET projects. AC: only project-associated bin/obj candidates; preview sizes and paths; no mutations.
- DEV-02: I can apply cleanup. AC: explicit apply, confirmation, containment checks, unrelated files retained, errors counted correctly.
- SYS-01: I can preview macOS cleanup. AC: audit completed, individual rules tested and explicit consent for destructive tasks.
- DEV-03: I can clean additional ecosystems. AC: each detector and artifact rule has isolated fixtures, risky dependencies opt-in.
- DIAG-01: I can inspect system/network state. AC: read-only commands, unsupported capabilities clearly reported.
- TUI-01: I can use interactive navigation. AC: shared engines, keyboard cancellation, English/Spanish, accessible plain CLI fallback.
- OBS-01: I can export reports/manifests. AC: versioned schema, no secrets, consistent totals.
- REL-01: I can install a release. AC: tested platform matrix, signed/checksummed artifacts as applicable, installation docs, license approval, no unsupported claims.

- NET-03: Inspect interfaces. AC: exact local selection, full inventory including loopback, separate up/running state and per-family route candidates, handle missing en0, VPN and virtual interfaces, ambiguous, absent, unavailable and unsupported routes.
- NET-04: Query safely. AC: strict HTTPS allowlist, TLS verification, environment proxy policy, bounded plain IP of the expected family, no redirects, fallback, retries, persistence or sensitive logs. Cover failures using controlled transports.
- SYS-02: I can preview each audited cleanup action. AC: all 20 legacy menu capabilities mapped; immutable dry-run, no mutating commands or persistent history during preview.
- SYS-03: I can manage SDKs and runtimes safely. AC: exact identifiers, active/protected version lists, dependency checks, explicit confirmation; unresolved dependencies block apply until verified.
- SYS-04: I can inspect and manage local Docker resources. AC: pinned verified local context, reject remote/unknown endpoints, recheck volume associations, typed confirmation even with --yes, no automatic volume removal.
- SYS-05: I can import legacy settings and inspect maintenance results. AC: opt-in import leaves source unchanged; atomic validated config, private history, explicit report export, per-action errors and net free-space delta clearly labeled.
- SYS-06: I can run quick maintenance. AC: Go/Xcode/Dart tasks each separately approved, process checks, unsupported tools reported; no unattended destructive default.

## Phase 6 — Mobile cleanup
- MOB-01: Scan Flutter projects. AC: identify Flutter SDK dependency in pubspec.yaml; inventory known build outputs and generated .dart_tool; preserve protected descendants and unrelated files.
- MOB-02: Scan React Native projects. AC: validate react-native dependency in package.json; inspect Android/iOS generated outputs, preserve node_modules, Pods, lockfiles and source; support monorepos without crossing project boundaries.
- MOB-03: Clean native Android/iOS. AC: validate Gradle/Xcode/SwiftPM project markers; inventory known generated output paths only; report unknown custom paths without deleting.
- MOB-04: Remove debug packages only. AC: classify APK/AAB/IPA using project/path evidence; unknown never assumed debug; preview and apply options match; protect release and unknown even within a parent directory.
- MOB-05: Apply mobile cleanup safely. AC: no mutation without --apply; active builds refused; release/unknown archives need separate consent; --yes cannot bypass; revalidate paths and plans; no global cleanup.
- MOB-06: Review a multi-project inventory. AC: deduplicate nested detections and candidate paths, group by ecosystem and variant, report estimated bytes and actual outcomes, no persistent writes in preview.
