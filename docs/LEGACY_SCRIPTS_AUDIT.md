# Legacy scripts audit
## safe-copy.sh (v1.1, included)
Observed: Bash, macOS stat/cp -pX, AppleScript folder selection or positional destination and sources, NUL-delimited file inventory, SHA-256, temporary files, mv -n, mount device check, retries for mktemp and copy/publish, fixed 2s retry wait and 1s per-file pause (skips verified files), three-error stop, local logs. No empty-directory preservation, no explicit dry-run/verify-only, no configurable delay, no durable fsync guarantee, limited mount identity/path race protection. Early fatal exits lack full summary; directory creation and source hashing are outside retry loop. Review destination collisions and final publication semantics on NTFS. Preserve original as reference only. Reported real run: 1,212 existing verified + 77 copied, no errors on resume.
## clean_bin_obj.sh (included)
NUL-delimited find, confirmation, recursive rm -rf on any bin/obj, counters. Postincrement in &&/|| can incorrectly count first successful deletion as error. No project validation, preview, containment or size reporting; traversal while deleting may produce errors. Do not distribute as safe cleanup. Replace with scoped scan/plan/apply.

## mac-cleanup (v2.0, included)
Static audit of the supplied Bash script; syntax checked, not executed on macOS. Twenty menu options and exit; six configuration keys. Preserve behavior as capabilities, not unsafe implementation details.

| Menu | Existing behavior | Migration safety / acceptance |
|---|---|---|
| 1, 20 | Storage report and threshold warnings | Read-only; report missing paths and measurement errors; default thresholds 5 GiB per monitored path and 100 GiB free |
| 2 | Xcode DerivedData removal | Require closed IDE/build processes, scoped plan and apply |
| 3 | Select iOS DeviceSupport directory | Preserve active device support and explicit protected entries; never infer obsolete solely from version |
| 4 | List/delete simulator runtime by UUID | Verify tool support, runtime identity and dependencies; explicit consent |
| 5 | Select AndroidStudio cache directory | Warn about Local History; protect active versions |
| 6 | List SDK packages, uninstall NDK/system images, list/delete AVD | Honor SDK location, verify exact package/AVD identity and dependencies; warn about local AVD data loss |
| 7 | Gradle cache removal | Check daemons; warn about downloads |
| 8 | Homebrew preview and cleanup --prune=all | Preview first; opt in to aggressive pruning |
| 9 | Go build cache | Resolve actual cache, explicit apply |
| 10 | npm cache verify and optional clean --force | Verify can mutate; distinguish it from read-only checks |
| 11 | Docker build cache prune, disk/volume inspection, single volume removal | Validate local endpoint and pin context; check references again; volume deletion separate high-risk consent |
| 12 | Dart analyzer cache | Check related processes and path |
| 13 | Yarn Classic cache | Restrict to supported major version; report unsupported versions |
| 14 | flutter doctor -v | May update caches; not a strict read-only diagnostic |
| 15 | Quick maintenance (Go, Xcode, Dart) | Individual consent; no implicit escalation |
| 16 | Toggle simulation | CLI dry-run must remain immutable for invocation |
| 17 | Settings and protections | Atomic validated configuration; no symlink writes |
| 18, 19 | History and Markdown export | Private logs, retention, explicit export, correct status and timestamps |
| 0 | Exit | Report partial failures and interruption accurately |

Existing safeguards: Darwin-only, rejects root, requires TTY, command availability checks, fixed home paths and ancestor symlink checks, process checks, default-negative confirmations, exact Docker volume name and ELIMINAR phrase, Docker socket scheme and environment checks. These are useful but not sufficient for race-safe deletion.

Findings:
- High: --dry-run can be toggled off; simulation still creates session logs/history/reports. Some external queries may have side effects. Define strict preview and separate explicit report export; never launch mutating tool commands in preview.
- High: protected versions are workstation-specific single values; runtime protection empty. Discover active dependencies, support lists and fail closed when unknown. Keep user-specific values out of public defaults. DeviceSupport/Studio selection is not evidence that a version is obsolete.
- High: Docker unix:// scheme alone does not establish daemon locality (e.g. forwarded sockets); context is not pinned across calls. Revalidate target and use explicit context; reject unknown/remote endpoints. Dangling volumes may contain important data. Never automate volume removal or allow --yes alone to authorize it.
- High: safe_path is lexical and checks symlinks before deletion, leaving time-of-check/time-of-use and mount-crossing risks; HOME and ancestor assumptions need validation. Never follow symlinks; revalidate path identity and mount boundary at apply.
- Medium: pgrep pattern checks are heuristics; not proof that files are unused. SDK uninstall and AVD deletion rely on user checks. Require dependency/process validation or explicit documented manual prerequisite.
- Medium: config read/write and state directories need ownership, permissions, symlink/ancestor validation and atomic writes. umask set after config load; legacy history/report logs may include private paths. Add retention and redact exported reports.
- Medium: operation errors are logged but not reliably aggregated into exit status; traps may report incomplete operations. Track per-action status and cancellation. Net free-space delta is not exact reclaimed bytes (other processes/APFS accounting).
- Medium: report uses fixed default locations while SDK tools honor ANDROID_HOME/ANDROID_SDK_ROOT; unify discovery. Report includes CoreSimulator Devices and Docker container storage for measurement only, not deletion. Preserve this distinction.
- Low: usage string says mac-maintenance.sh; normalize naming. Config prompt suggests '-' for all settings but numeric settings reject it; document.

Legacy configuration: ~/.config/mac-maintenance.conf; keys THRESHOLD, MIN_FREE, KEEP_NDK, KEEP_RUNTIME, KEEP_DEVICE, KEEP_STUDIO. History TSV and Markdown reports under ~/.local/share/mac-maintenance. Import only by explicit opt-in; never modify originals. The supplied legacy script includes machine-specific version defaults; review before public release.

## myip (included)
Static audit; syntax checked. Three sections: ipconfig getifaddr en0 (local IPv4), ifconfig piped through grep inet and exclusion of 127.0.0.1 (other IPv4 lines), curl -s ifconfig.me (public IP). No flags, no configuration, no explicit timeout or error handling. Last echo can mask earlier command failures. No IPv6 reporting, interface association or route selection; en0 is not guaranteed to be active. The public-IP request uses a third-party endpoint without explicit HTTPS in the command, and is automatic. Do not assume server behavior or availability.

Migration: use Go net.Interfaces and per-interface addresses, distinguish loopback/link-local/private/global and IPv4/IPv6, report interface names/state; determine default-route interface separately where supported, allow --interface and avoid claiming a unique local IP. Default command is offline; --public explicitly opts in to a documented HTTPS provider with bounded timeout, HTTP status/response validation and netip.ParseAddr, no silent fallback or request logging of IP. Provider sees request IP; VPN/proxy/NAT may affect returned address. Mock HTTP and interface enumeration; test no network by default, empty interfaces, errors, dual stack, malformed response, timeout, cancellation and non-2xx. Preserve ability to show all three legacy sections via explicit --all (includes public lookup). Proposed migration changes are intentional safety improvements, not claims about existing script behavior.

## Supplemental static findings · 2026-12-12

The initial observations above are retained. These additional findings inform future requirements. No legacy command was executed for this review.

- Safe Copy lines 35–53 allow destination `/out` with sources `/out/group/photos` and `/input/group`. A file at `/input/group/photos/new.jpg` would map into the first source. Check all source and projected destination relationships before writing. Lines 95–110 check the mount before a retry wait. Check again after waiting. The disappearance of a temporary name alone cannot establish publication of the intended file.
- .NET cleanup lines 39 and 46 can count the first successful removal in each category as an error. Traversal errors are lost and summary output can mask failure.
- macOS maintenance lines 36–37 and 141–150 allow persistent state during simulation. Line 196 can disable it. Lines 190 and 194 can run npm verification and Flutter Doctor in normal mode without separate confirmation. Flutter Doctor is a diagnostic with possible cache effects. General Flutter cache deletion would be new work.
- The IP script filters text with an unescaped regular expression and can repeat the primary address. Its final echo can mask lookup failure. Preserve the three views only through an explicit combined request.
