# Phase 3 · Block A engineering report

12 December 2026 · Stages 3.1 and 3.2 · Uncommitted work against the accepted `v0.2.1` revision `d290184`

## Executive summary

| Decision | Status |
| --- | --- |
| Block A engineering | Implemented and verified locally. Ready for owner review. Remote CI pending. |
| Block A empirical filesystem feasibility | **Open.** The mounted-volume laboratory has no execution approval. There are no validated production profiles. |
| Phase 3 acceptance | **Pending.** Standard APFS, case-sensitive APFS and Tuxera NTFS still need empirical evidence. Final Tuxera acceptance also requires dedicated disposable physical media. |

The CLI still offers help, version, configuration validation and network utilities. The new package only observes filesystem state and evaluates preflight evidence. All publication experiments are in tests. No inventory, manifest processor, copy engine, production cleanup, retries, progress or command integration was added. Blocks B through D have not started.

## Documentation and baseline

The [Phase 2 acceptance addendum](PHASE_2_REPORT.md#phase-2-acceptance) closes the five review findings and links passing remote checks for main and the tag at the same revision. Its previous 25,150 bytes were verified as an exact prefix. Phase 1 and the ten-milestone roadmap remain byte-identical. README, changelog and decision records now identify v0.2.1 as accepted and v0.3.0 as under development.

The [safety contract](SAFE_COPY.md) separates current observations from future obligations. It covers privileges, side effects, temporary ownership, strategy evidence, bounded cancellation, manifest trust and limits. The [CLI examples](CLI_SPECIFICATION.md#future-commands) describe future explicit path arguments. Configuration schema 1 and its experimental 250ms delay are unchanged.

## Architecture and repository structure

| Location | Role |
| --- | --- |
| `cmd/chalchi`, `internal/cli` | Unchanged command, signal and rendering boundaries |
| `internal/{config,i18n,logging,network}` | Unchanged settings, messages, diagnostics and network behavior |
| [`internal/safecopy`](../internal/safecopy) | New typed observations, pure policy and platform adapters. Independent of CLI and configuration. |
| `internal/safecopy/*_test.go` | Synthetic decoder and policy tests, private native experiments and a separately tagged image test |
| `docs`, `.github/workflows` | Decisions, acceptance evidence, future procedure and build matrix |
| `configs`, `scripts/legacy` | Unchanged settings and historical references |

### Identities and policy

`OpenRoot` walks a clean absolute path with no-follow component opens, records each ancestor and retains a root descriptor. `Revalidate` compares the original chain and the held directory. `Inspect` walks a clean relative path and compares name, descriptor, mount and capability snapshots. Test coverage includes the same root inode moved under a replaced parent. Closing the root also invalidates copies of its handle.

`FileIdentity` records type, device, inode, generation, ownership, flags, links, size and change signals. `MountIdentity` binds device, filesystem ID, UUID, type, subtype and mount flags. `VolumeCapabilities` independently represents the two publication declarations, case behavior, extended attributes and lack of permissions. A read can succeed even when `Trust` blocks future writes.

`ValidationEvidence` records a specific strategy, profile, state and review reference in private fields. `PublicationStrategy` prefers exclusive rename, then an independently qualified hard link before transfer. `SafetyDecision` carries a state, strategy and fixed denial reason. Unknown, declared, validated, unsupported and unsafe outcomes remain distinct. The selector compares original and current directory observations, checks a complete exact profile and rejects uncertain or conflicting evidence. No automatic strategy switch is available. Tests alone contain synthetic reviewed profiles. Configuration, manifests and environment variables cannot populate a production catalog.

### Adapter and dependency assessment

The approved [`golang.org/x/sys v0.51.0`](https://pkg.go.dev/golang.org/x/sys@v0.51.0) was downloaded and verified. Its module requests Go 1.26.0 and declares no further dependencies. It became a direct dependency for Darwin `unix` bindings. Both checksums already existed in `go.sum` and matched the downloaded module.

| Item | Verified value |
| --- | --- |
| Module | `h1:GiQbI5SIsPK6ijvHbEJTccHfVpu1NeUOzk2I0ojkU/s=` |
| Module file | `h1:hNLxWAXmnKAxqDtdwIYC4bM9oQPEecfsnNMuSxOs3og=` |
| License | BSD-3-Clause. Preserve copyright, terms and disclaimer when distributing source or linked binaries and respect the non-endorsement clause. |
| Vulnerabilities | Module scan, reachable test-inclusive scan and tagged harness source scan reported none against the database updated 2026-12-11 21:51:05 UTC. Results are time-bound. |

The Go toolchain remained unchanged. Dependencies, scanner and builds used temporary caches or output directories. `x/text` was not added to the module requirements. The future Unicode implementation remains in B. `go version -m` confirmed neither native CLI links the new direct dependency.

Only `darwin && cgo` calls [`fgetattrlist`](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/man/man2/getattrlist.2). The selected Go bindings lack that function. The wrapper uses Apple SDK headers and compile-time layout checks, borrows the descriptor and writes synchronously into a bounded pointer-free Go buffer. It retains no Go pointer or descriptor. Go verifies byte count, returned masks, exact fixed payload sizes, ACL offsets and security structure before producing typed evidence. Each capability bit requires its matching validity bit. No additional C API, numeric syscall, `futimens` or third-party filesystem framework was added.

On the native test fixture Darwin returned the requested volume attribute without echoing the `ATTR_VOL_INFO` request qualifier. An omitted extended security bit left ACL trust unresolved. An empty security payload also fails closed. This can disqualify ordinary directories. Darwin without cgo retains basic inspection but returns unknown volume attributes and no trusted write result. Other platforms return typed unsupported results. A future Homebrew build needing this adapter will need native SDK and cgo checks on each supported architecture.

## Threats and remaining limitations

- A descriptor can follow a relocated directory. Rewalking names reduces exposure without eliminating time-of-check/time-of-use windows. Device reuse, remounts, changes between checks and writes through other handles remain possible.
- Trusted ancestors and effective ownership are essential. Group or world write, ambiguous ACLs, ignored ownership, unsupported attributes, changed mounts and unverified driver options block authorization. The temporary fixture experiments exercise primitives under test isolation. They cannot establish production trust.
- Independent final SHA-256, sidecar safety, stable source and temporary identity, and preservation of ambiguous entries remain mandatory. A checked name followed by unlink cannot guarantee inode-conditional removal. No claims cover hostile same-user processes, kernel defects, driver failures, power loss or hardware faults.
- The image harness and exact commands are unexecuted. A matching bundle on disk provides no proof of the active Tuxera driver. Unknown driver settings and effective ACL handling remain blockers even if basic primitives pass.

## Verification results

Local host · macOS 27.2.1, ARM64, Apple SDK 27.2, Go 1.27.5. Application tests used synthetic inputs, private directories, controlled transports and local loopback listeners. Dependency retrieval and vulnerability database access were separate. No live public IP request, personal drive inspection, mounted laboratory operation or legacy script execution was performed.

| Check | Actual result |
| --- | --- |
| `gofmt -l .`, `go mod verify`, `go mod tidy -diff`, `go vet ./...` | Passed with no formatting or tidy differences. Modules verified. |
| `CGO_ENABLED=1 go test -count=1 ./...` and JSON event run | Seven packages passed. 56 top-level tests and three fuzz seed suites. Zero failures or skips. |
| `CGO_ENABLED=0 go test -count=1 ./...` | Seven packages passed including missing-adapter checks. |
| `go test -count=1 -race ./...` | Passed. Five additional shuffled race runs of safecopy, cli and network passed. |
| `go test -count=1 -cover ./...` | safecopy 87.6%, cmd/chalchi 73.3%, cli 96.0%, config 94.6%, i18n 100%, logging 100%, network 91.0%. Tagged experiments excluded. |
| `go test -count=5 ./cmd/chalchi -run '^TestUnixSignals$'` | Passed all repetitions. |
| Bounded fuzzing, 10 seconds each, two workers | Final `FuzzCapabilities` run passed 1,255,374 executions. `FuzzConfig` passed 51,339 and `FuzzPublicIP` passed 348,284. |
| Native private experiments | Both strategies preserved an existing file and rejected occupied directory and symlink names. Each passed 100 two-writer races with one winner. Link pairs retained identical content and passed the two-to-one link transition checks. |
| `govulncheck@v1.11.0` | Passed `-scan module` from the package, `-test ./...` from the module root and `-test -tags safecopy_volume_tests ./internal/safecopy`. Static scans did not run the laboratory. |
| Git, workflow and procedure | `git diff --check` passed. YAML parsed locally. All six proposed shell blocks passed `zsh -n` syntax checks only. |
| `safecopy_volume_tests` | Compiled with `go test -c` and passed tagged vet. Execution deliberately excluded pending authorization. |

The ordinary tests exercise valid, clear, invalid and missing capability masks, malformed attributes, descriptor ownership, stale profiles, strategy locking, uncertain publication, hostile permissions, FIFO and symlink rejection, changed files and directories, replaced roots and ancestors. The synthetic laboratory gate rejects mismatched authorization, arbitrary targets, ambiguous receipts, unknown identities, wrong drivers and ignored ownership.

### Build matrix

| Target | Build evidence | Execution evidence |
| --- | --- | --- |
| Darwin ARM64, cgo on | `go build ./...`, CLI and tagged test binary passed | Native tests and race passed. Tagged binary never executed. |
| Darwin ARM64, cgo off | All packages and CLI passed | Native tests passed. Race requires cgo on this host. |
| Darwin AMD64, cgo off | All packages, CLI, network and safecopy test binaries cross-compiled | Native AMD64 execution unavailable |
| Linux AMD64, cgo off | Same cross-builds passed | Native Linux tests unavailable locally. Ubuntu CI pending. |
| Windows AMD64, cgo off | Same cross-builds passed | Windows execution unavailable locally. Windows CI compilation pending. |

The amended workflow retains both original runners, Windows compilation, pinned actions, vet, race, existing fuzz tests and vulnerability checks. It adds all-package builds, capability fuzzing, explicit Darwin architecture and cgo checks, a tagged **compile-only** check and cross-compilation. No remote job was triggered for this work.

### CORE and NET regressions

| Story | Evidence from the passing suites |
| --- | --- |
| CORE-01 | `TestReadOnlyCLI`, `TestFreshHelpAndVersion`, `TestArgumentFailures`. Both native binaries retained help and rejected `copy` with exit 2 in a disposable home. |
| CORE-02 | `TestReferenceDefaults`, `TestLoadPrecedence`, `TestStrictYAML`, `TestDurations` and `TestPolicy`. Both binary validations returned schema 1 success. |
| CORE-03 | `TestCatalogs`, `TestJSON` and bilingual help checks. Development version JSON remained `dev`. |
| CORE-04 | `TestOnlyFixedDebugEvent`, `TestValidationAndPrivacy`, `TestOutputFailure` and isolated home checks. |
| CORE-05 | `TestCancellation` and repeated `TestUnixSignals` preserved interruption 130 and termination 143. |
| CORE-06 | Local module, format, vet, build, test, race, fuzz and vulnerability gates passed. Remote evidence pending for these changes. |
| NET-01 | `TestOfflineInventory`, `TestScopeBoundaries`, `TestAddressNormalization` and `TestNoOutbound` preserved offline selection. |
| NET-02 | `TestNetworkSettings`, `TestNetworkSelectionAndSignals`, `TestTimeoutAndCancellation` and `TestBodyDeadline` covered consent, partial results and cancellation. |
| NET-03 | `TestDarwinRIB`, `TestRoutes`, `TestNetworkContract` and `TestAddressDiagnostics` covered routes and localized partial inventory behavior. |
| NET-04 | `TestTCPHandshakeFailures`, `TestTLSVerification`, `TestProxySyntax`, `TestProxyAuthenticationAndRedaction`, `TestPublicParser` and `FuzzPublicIP` covered transport and parser protections. |

## Preservation and file inventory

Each script was compared with `git show v0.2.1:<path>` through `cmp`. All four matched byte for byte. SHA-256 values were computed by reading the files only.

| Historical script | SHA-256 |
| --- | --- |
| `clean_bin_obj.sh` | `4a38b64c140ea7895a4a82eee23ca678db0494f90f02ace268b23587eab0b4cf` |
| `mac-cleanup.sh` | `7603347189a4e069b55816f967de13f46b5f7dd4d470ce789050c20a23b1a94c` |
| `myip.sh` | `1babe0bfc3de9ff85f45c04b59ef766b4bf40da7b7373a354873ec643080d0b1` |
| `safe-copy.sh` | `a2f8dbe0217e34666802602b3f43a77f61a0a7babb1b9f9bf8693dece2bae715` |

**Created** under `internal/safecopy/`

- `root.go`, `root_darwin.go`, `root_other.go`, `safety.go`, `attributes.go`, `attributes_darwin.go` and `attributes_nocgo_darwin.go`
- `root_darwin_test.go`, `root_other_test.go`, `safety_test.go`, `attributes_test.go`, `attributes_darwin_test.go` and `attributes_nocgo_darwin_test.go`
- `primitives_darwin_test.go`, `lab_guard_darwin_test.go` and `volume_darwin_test.go`

**Created** under `docs/` · `SAFE_COPY.md`, `PHASE_3_LAB.md` and `PHASE_3_BLOCK_A_REPORT.md`.

**Modified** · `go.mod`, `.github/workflows/ci.yml`, `README.md`, `CHANGELOG.md` and these files under `docs/` — `ARCHITECTURE.md`, `CLI_SPECIFICATION.md`, `DEFERRED.md`, `PHASE_2_REPORT.md`, `REQUIREMENTS.md`, `SECURITY.md` and `TESTING_STRATEGY.md`.

`go.sum`, earlier implementation packages, default settings, Phase 1 report, roadmap and legacy references remain unchanged. No commit, push, tag or release was made.

## Laboratory and recommended next action

Review the engineering changes and the [exact proposed laboratory procedure](PHASE_3_LAB.md) before deciding on a separate authorization. It specifies one new 1 GiB UDRW image per case, at least 4 GiB available for one case, matching authorization and identity gates, two mount cycles, synthetic changes, abort conditions and manual cleanup. It accepts no existing external disk. Tuxera image creation, active driver identity, permission semantics and representativeness are unverified. No substitute NTFS driver is permitted.

Keep Block A acceptance open pending that evidence and owner review. Keep B, C and D closed. The later physical acceptance test requires its own approval.

## Engineering and laboratory remediation

13 December 2026 · v0.3.0 · Block A only · Local changes against `d290184`

### Executive summary and decision

Seven audit findings have engineering evidence for closure. Three are partially resolved. The strongest outstanding constraint is reproducible on an ordinary private APFS directory. A successful security query can omit the requested attribute. The implementation preserves that result as unknown and refuses trust. This can prevent even the proposed laboratory from starting.

| Decision | Current assessment |
| --- | --- |
| Engineering remediation | **APPROVE WITH CONDITIONS** for owner review. Seven resolved, three partial, none untouched. |
| Laboratory readiness | **REJECT execution.** Live topology, driver attribution and positive ACL evidence remain open. Only compile and static checks of the tagged harness ran. |
| Empirical filesystem feasibility | **Unproven.** Zero production validation records. Private local tests do not qualify a profile. |
| Block A acceptance | **Pending** owner review and required empirical evidence. |
| Formal Phase 3 acceptance | **Pending.** No authorization for Blocks B, C or D. Physical Tuxera acceptance is a separate future decision. |

The prior report remains intact above. This addendum supersedes its readiness assessment. No new dependency, additional native API, public command, production write or cleanup implementation was introduced in remediation.

### Finding matrix and root causes

Statuses apply to the audited engineering defects. They do not certify operation on mounted media.

| ID | Status | Root cause | Correction and supporting evidence |
| --- | --- | --- | --- |
| H-01 | **PARTIALLY RESOLVED** | A textual receipt and a device name could not establish the backing chain or exclude reuse. | Compare original workspace and image, fresh attach and live image plists, mounted descriptor, virtual controller, registry path, store and synthesized volume. `TestToolPlist` and `TestSynthesizedVolumeBinding` reject inconsistent and reused evidence. Actual schemas and the live file-to-controller association remain unverified. |
| H-02 | **RESOLVED** | The experiment could continue after weak trust evidence. | Require a separate positive isolation decision before mutations. `TestLaboratoryGate` shows zero calls in 23 negative cases. `TestRecheckAfterWait` blocks a second call after simulated expiry. Unknown primitive capability alone passes the synthetic positive case. |
| H-03 | **RESOLVED** | Manual path checks could select a replacement image. | Withdraw the deletion commands. The harness retains everything outside explicit disposable trial operations. `TestLaboratoryReconciliation` rejects missing detach proof, changed parent, replaced mount directory, wrong receipt and same-content replacement of a private regular file. |
| M-01 | **PARTIALLY RESOLVED** | Security omission, empty payloads and ACL semantics lacked independent evidence. | Six typed states, distinct validity masks, bounds and conservative trust are tested by `TestACLDistinctions`, `TestACLCapabilityMask`, `TestNativeACL` and `FuzzACL`. Positive absence on an ordinary APFS directory is still unproven. |
| M-02 | **RESOLVED** | A held root could remain valid while a relative ancestor moved. | `TestRelocatedRelativeChain` checks move, replacement, replacement preserving the leaf and symlink substitution between open and revalidation. All fail with the root unchanged. The released descriptors report `EBADF`. |
| M-03 | **RESOLVED** | Counting successful calls lost the association with the published file. | `TestPrivatePublicationPrimitives` binds each result to a candidate and rejects swapped identities, wrong digests and an injected I/O error. `TestOtherOccupiedNames` verifies unchanged directories and symlinks. |
| M-04 | **PARTIALLY RESOLVED** | Installed software and a late check could not identify the active mounted driver. | Require pinned activation before creation and repeat it with mount type and bundle checks before trials. `TestTuxeraEvidence` and `TestDriverBoundVolume` reject missing, duplicate, wrong-version, contradictory and substitute evidence. Live per-mount attribution is pending. |
| M-05 | **RESOLVED** | An early abort could leave owned descriptors and insufficient status information. | Track roots on open, close walks on return, close roots in reverse order on test cleanup and record stage, uncertainty, completion and a private commitment. `TestLaboratoryReconciliation` exercises closure after partial progress, repeated cleanup and rejected abort states. |
| L-01 | **RESOLVED** | Content-only checks missed replacement and omitted hard-link behavior. | `TestPrivateSidecars` verifies eight fresh canaries across both primitives, checking identity and digest throughout. Actual aging and remount effects remain empirical questions. |
| L-02 | **RESOLVED** | Observation and destination eligibility shared a success path. | `TestRootRoleAndStickyMode` rejects observation-only and volume roots even with synthetic validation, and rejects trust based on a sticky bit. `TestSelection` and `TestProfileBinding` retain the other policy gates. |

### ACL reproduction, corrections and trust

Before modifying the adapter, a private mode 0700 APFS fixture advertised extended security. These were successful `fgetattrlist` responses. The references below are offset and byte length. No personal paths or principals are recorded.

| Fixture and query | Total bytes | Returned common mask | Reference |
| --- | ---: | --- | --- |
| Fresh directory, flags 0 or `FSOPT_REPORT_FULLSIZE` | 32 | `0x80000000` | `(0, 0)` |
| Same directory, `FSOPT_PACK_INVAL_ATTRS` alone or with full-size reporting | 32 | `0x80000000` | `(8, 0)` |
| Private parent with a single inheritable deny entry and its inheriting child | 100 | `0x80400000` | `(8, 68)` |

The private deny fixture restricted extended-attribute writes without granting access. The final native regression again logged omission on the ordinary directory and detected a deny on the parent and inheritance on the child. Positive absence, valid empty records, mutation grants and corrupt data were exercised synthetically. [XNU attribute packing](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/vfs/vfs_attrlist.c#L1945-L1959) and the [security fallback](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/vfs/kpi_vfs.c#L2705-L2726) explain why an omitted bit cannot establish a unique cause. [Full-size reporting](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/man/man2/getattrlist.2#L244-L257) helps detect truncation and did not restore the bit here.

The adapter retains its 4 KiB bounded, synchronous, borrowed-descriptor design. SDK assertions check masks and layouts. The decoder validates returned groups, total length, the eight-byte reference and exact offset, security magic, 44-byte header, count, supported flags and exact 24-byte ACEs up to 128. It rejects extra and truncated data. Only explicit `KAUTH_FILESEC_NOACL` with clear flags and no entries qualifies as absence. An empty ACL, populated ACL, omission, unavailable query and malformed response remain distinct. Causes include denial, invalid descriptor, unsupported operation, omission, malformed data and truncation.

The security validity bit `0x400` is independent of extended attributes `0x4000`. Inherited and inheritable permissions, denies and possible write, append, delete, child replacement, security and ownership grants are recorded conservatively. The code cannot infer effective access for every principal. Effective caller access, owner, mode, flags and enforcement of permissions must independently qualify. Ignored and synthetic ownership remain blocked. A group/world-writable sticky parent fails production policy. The separate laboratory rule for the exact root-owned temporary parent still needs positive ACL and ancestor evidence. See the [trust table](SAFE_COPY.md#security-evidence).

### Outstanding native API decision

**Separate approval requested for an isolated Darwin cgo investigation only.** No such call has been introduced. The smallest proposed probe uses `filesec_init()`, `fstatx_np(fd, &sb, filesec)`, `filesec_query_property(filesec, FILESEC_ACL, &present)` and `filesec_free(filesec)`. The local Apple SDK declares these in `sys/stat.h` and `sys/fcntl.h`. The [Libc ACL wrapper](https://github.com/apple-oss-distributions/Libc/blob/main/posix1e/acl_file.c#L67-L83) alone would leave the underlying failure semantics to resolve.

Borrow the already verified descriptor synchronously, never close or retain it, keep the structure and allocation in C, and free every successful allocation on every return. Check each return value and compare the returned file identity with the held descriptor. Preserve sanitized allocation, access, unsupported, descriptor and query errors. A null result, missing property or `ENOENT` alone cannot prove absence. Compare private absent, populated, inherited and unavailable cases and investigate whether both paths share the same kernel ambiguity. Keep all ambiguous outcomes blocked. Darwin without cgo remains unknown and other targets unsupported. This proposal grants no production relaxation and requires no mounted test.

### Relative inspection and publication evidence

Relative inspection retains every component and leaf, bounded by 128 components and 4,096 bytes. Revalidate the root, compare each descriptor against its original observations and its no-follow name under the retained parent, then recheck the root. Revalidate mount, capabilities, ACL, access and trust. A complete mount matching the immediate parent yields a candidate subdirectory. A mount transition or incomplete evidence cannot authorize selection. These observations cannot reserve names, provide a snapshot or prevent a hostile same-user race.

The private suite ran 100 synchronized contests per strategy per invocation. Each candidate carries its name, identity and verified expected SHA-256, result and observation. Require one success, one `EEXIST`, exact winner identity and digest at the destination, and an unchanged loser. Allow only the expected change time and link count transitions. Check rename source disappearance, the two-name link state, one retained pair and the remaining 99 single-link outcomes. Existing files, directories and symlink conflicts stay intact. No fallback is used. Fresh `._` canaries protect temporary, final, directory and unlink names for both strategies. The real 185-second interval and post-remount comparisons are confined to the disabled harness.

### Laboratory isolation and reconciliation

The [revision 2 procedure](PHASE_3_LAB.md) specifies exact proposed calls, authorization, capacity, driver pins, structured verification, stop rules and [manual recovery](PHASE_3_LAB.md#abort-and-manual-recovery). It retires cleanup by session variables. The test accepts one expiring case decision bound to UID and nonce. The operator must independently ensure an isolated host without personal drives or competing mount managers. The approval string cannot authenticate a person.

The proposed sequence binds an exclusive private workspace to a single original image, an empty image-service baseline, consistent fresh and live plists, a virtual whole disk, actual store, optional synthesized APFS container, mounted leaf and UUID, active driver and private trial directory. A surviving mount directory must match the original object. Independent mount and device evidence must agree. Reject other attachments, unknown isolation, driver substitution, lost access, ambiguous receipts and changed state. Renew the proof before sensitive operations, after waits, before publication and before normal detachment. Only primitive availability can remain unknown for a contained experiment.

Track partial stages before tool calls. Cleanly release owned descriptors even on ordinary test aborts. Treat timeouts, missing receipts and hard termination as uncertain. Successful detachment requires an empty image listing and revalidated parent, image and detached workspace. A private commitment binds the approval and original parent and image identity fields. It never replaces current verification. Even a completed run retains its image. There is no automatic image deletion, force detach or recovery by device number. Uncertain objects must remain in place. Live tool schemas, per-mount attribution, path races in external tools and hard-kill behavior cannot be established with these fixtures.

### Verification on the final engineering changes

Local Darwin ARM64, macOS 27.2.1, SDK 27.2 and Go 1.27.5. Tests used private temporary fixtures, in-memory inputs and local loopback listeners. The tagged test was absent from the normal test list. The CLI dependency graph excludes `internal/safecopy`.

| Check | Observed result |
| --- | --- |
| `gofmt -l .`, `go mod verify`, `go mod tidy -diff`, `go vet ./...` | Passed. No formatting or module delta. |
| `CGO_ENABLED=1 go test -count=1 ./...` and `CGO_ENABLED=0 go test -count=1 ./...` | All seven packages passed in each mode. A separate cgo JSON run counted 68 top-level tests and four fuzz seed suites, with zero failures or skips at any level. |
| `go test -count=1 -race ./...` | Passed. Five additional shuffled race iterations of `./internal/safecopy` and five runs of `TestUnixSignals` passed. |
| Native builds | `go build ./...` and the CLI built with cgo on and off. Both binaries passed English and Spanish help, network help, version JSON, schema 1 validation and unknown `copy` exit 2. |
| Cross-builds | Darwin, Linux and Windows AMD64 with cgo disabled passed all-package and CLI builds and compilation of network and Safe Copy test binaries. Execution on those targets was unavailable locally. |
| Tagged harness | `CGO_ENABLED=1 go test -c -tags safecopy_volume_tests` for `./internal/safecopy` with a private output path and tagged `go vet` passed. No tagged binary was executed. |
| Vulnerability checks | `govulncheck -test ./...`, the tagged test source scan and module scan reported no known vulnerabilities. Database timestamp 2026-12-11 21:51:05 UTC. Local scanner built from available `x/vuln` v1.10.0 source reports `v0.0.0` development metadata. The CI pin v1.11.0 was unavailable for this rerun. |
| Preservation | `git diff --check` and whitespace checks including new files passed. Workflow YAML parsed. Both proposed shell fragments passed syntax-only `zsh -fn` validation. All four historical scripts matched `git show v0.2.1:<path>` through `cmp` and the SHA-256 values above. None was executed. |

The [CORE and NET evidence table](#core-and-net-regressions) applies to the repeated suites. CORE-01 through CORE-06 retained command behavior, configuration, localization, privacy, cancellation and local build checks. NET-01 through NET-04 retained offline inventory, consent and cancellation, routes and diagnostics, transport, proxy and parser tests. The network tests used controlled endpoints. No live public IP lookup was needed. Remote CI has not run for these uncommitted changes.

`go test -count=1 -cover ./...` measured **86.8%** for Safe Copy, previously 87.6%. The new ACL and revalidation branches changed the set of statements. The measurement excludes tagged runtime behavior and test-only helpers. Other results were cmd/chalchi 73.3%, cli 96.0%, config 94.6%, i18n 100%, logging 100% and network 91.0%.

Each final fuzz run used `-run '^$'`, one named target, `-fuzztime=10s` and `-parallel=2`. Counts are from the final run only.

| Target | Executions | Result |
| --- | ---: | --- |
| `FuzzCapabilities` | 1,006,168 | Passed |
| `FuzzACL` | 1,028,647 | Passed |
| `FuzzConfig` | 5,051 | Passed. The counter stopped increasing after the first reporting interval. |
| `FuzzPublicIP` | 332,539 | Passed |

No final local gate failed. The native non-ARM64 runs, exact pinned scanner rerun, remote CI, mounted trials and physical validation are outside these results. No image creation, formatting, attachment, mounting, detachment, external-drive inspection, driver preference change or legacy execution occurred.

### Remediation file inventory and preservation

Changes below are relative to the initial uncommitted Block A implementation described above.

- Created under `internal/safecopy` — `acl.go`, `acl_test.go`, `lab_binding_darwin_test.go`, `lab_checks_darwin_test.go` and `lab_plist_darwin_test.go`.
- Updated under `internal/safecopy` — `attributes.go`, `attributes_darwin.go`, `attributes_nocgo_darwin.go`, their three test files, `root.go`, `root_darwin.go`, `root_darwin_test.go`, `safety.go`, `safety_test.go`, `primitives_darwin_test.go`, `lab_guard_darwin_test.go` and `volume_darwin_test.go`.
- Updated `.github/workflows/ci.yml` to fuzz ACLs alongside capabilities. Updated `README.md`, `CHANGELOG.md` and `docs/{ARCHITECTURE,DEFERRED,SECURITY,TESTING_STRATEGY,SAFE_COPY,PHASE_3_LAB,PHASE_3_BLOCK_A_REPORT}.md`.
- The initial report's 15,088 bytes and safety contract's 15,314 bytes remain exact prefixes. The laboratory document replaces an unexecuted proposal and records its original digest. The original 25,150-byte Phase 2 report remains an exact prefix. The Phase 1 report, roadmap, CORE and NET source, settings, `go.sum` and legacy files match v0.2.1. No further dependency change, commit, push, tag or release was made.

### Remaining blockers and recommended next action

Review the three partial findings and decide separately on the minimal native ACL investigation above. Keep execution on hold until ACL absence, image-to-controller evidence, effective driver identity and safe recovery can be established. Any later disposable-image run requires its own explicit approval. Evaluate standard APFS, case-sensitive APFS and Tuxera NTFS individually, including side effects, aging, remount persistence, permissions, case and normalization behavior. exFAT and HFS+ remain optional. Final Tuxera qualification also requires separately approved dedicated disposable physical media. Keep Block A and formal Phase 3 acceptance open.
