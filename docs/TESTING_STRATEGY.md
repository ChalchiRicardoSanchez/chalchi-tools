# Testing strategy

## Phase 1 checks

Use a pinned Go toolchain. Require an empty `gofmt -l .` result, `go mod verify`, `go vet ./...`, `go test ./...`, `go test -race ./...` on supported runners, `go build ./cmd/chalchi` and a successful govulncheck scan. Run macOS and Linux CI plus a separate Windows compilation check. Cross-compilation alone provides no native runtime evidence. Test inputs remain offline. Keep dependency retrieval separate.

Cover CORE-01 through CORE-06 with isolated CLI invocations, subprocess checks, parser and merge tables, bounded fuzzing, signal delivery to a ready helper, privacy fixtures and filesystem snapshots. Use disposable home, working and configuration directories. Compare the complete reference YAML with typed defaults. Never parse a real user's configuration in tests. Record local and remote evidence separately. No story is accepted solely on the basis of a plan.

## Future feature checks
Unit tests: options precedence, duration parsing, hashes, path rules, retry schedule, report counters, project detection. Integration tests in temporary directories: multi-root copy, names with spaces/Unicode, zero-byte and large files, conflict preservation, resume, cancellation, dry-run and verify-only, symlinks, nested roots, case collisions. Inject failures in create/read/write/hash/rename and mount identity; assert three retries and stop threshold. Cleanup tests include unrelated bin/obj, symlink escape, changed plan, denied permission, no-write preview and explicit apply. Network tests mock interfaces and HTTP; no external service dependency. CI: gofmt, go vet, go test ./..., race tests on supported platforms, build matrix as platforms mature. Manual macOS/NTFS test on disposable data, then eject/remount and verify; never claim NTFS compatibility from Linux CI alone.

System cleanup: use fake executables and temporary HOME fixtures, never actual cleanup commands. Test every audited menu capability, immutable preview, root/platform refusal, dependency and process checks, protected version lists, symlink/ancestor/mount escapes, context changes, Docker remote/forwarded endpoint rejection and typed consent, tool errors, config import/atomicity, history retention and partial failures. Network: mocked IPv4/IPv6 interfaces, route unavailable, offline default (assert zero HTTP), explicit HTTPS, timeout, cancellation, non-2xx and invalid body. Bash syntax checks are not runtime validation.

Mobile fixtures: Flutter/RN/native Android/iOS, nested monorepos and flavors, APK/AAB/IPA debug/release/unknown, mixed build parents, custom build paths, source-like bin/build directories, signing material, Pods/node_modules, active-build refusal, overlapping candidates, symlinks and mount escapes, dry-run zero writes, partial failure, revalidation and accurate byte accounting. Mock tooling; no actual flutter/gradle/xcode cleanup on user data. Manual disposable project tests on macOS before claiming support.

## Phase 2 checks

Retain all CORE gates. Exercise synthetic interface/address snapshots and routing messages, HTTP transports and isolated CLI calls. Count transport calls for local, invalid, cancelled and authorized requests. Test IP family and reserved prefix boundaries, proxy and TLS failures, redirects, read limits, partial reports, both languages and unchanged files. Run bounded FuzzPublicIP alongside FuzzConfig. Only the owner performs optional live lookups. See the Phase 2 report for commands and limitations.
