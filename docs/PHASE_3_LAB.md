# Block A disposable-image laboratory · revision 3 design

**Execution remains rejected.** Revision 3 is a design for an independently isolated laboratory. The [tagged harness](../internal/safecopy/volume_darwin_test.go) still implements revision 2. Its [guard](../internal/safecopy/lab_guard_darwin_test.go) requires positive ACL absence, and its invocation is withdrawn. No executable exception, production write permission or validated profile results from this design.

## Independent isolation

Before any preparation, the owner must verify a dedicated disposable host or VM against its provisioning record and current host or hypervisor configuration. Record the instance, reviewed code, OS build, architecture, operator, case, private storage assignment and expiry outside the test process. Require one non-root operator, trusted system services and exclusive control of the tree. Exclude personal data, shared folders, device passthrough, external or network storage, remote access, competing writers and other mount managers. A guest assertion, environment value or sticky parent alone cannot establish these conditions. Loss of control or an unverifiable configuration stops the case.

### Proposed APFS-only exception

Keep every ownership, permission, access, identity and mount check below. Explicit `ACLAbsent` continues to satisfy only the ACL check. The sole proposed exception concerns a well-formed, stable security omission on an individually approved APFS build and case under verified isolation. Require declared extended security and enforced ownership. For each object relying on the exception compare the held descriptor and no-follow name, and require repeated matching observations of the [measured response](PHASE_3_BLOCK_A_ACL_RESEARCH.md#return-values-and-errno) with full-size reporting, total length 32, common mask `0x80000000`, other groups clear and reference `(0,0)`. The decoded state alone cannot distinguish every wire shape.

Keep the result `ACLOmitted`. Repetition cannot prove an unchanged underlying ACL or absence of other writers. The independent environment must exclude those writers. Reject other omission shapes, empty or populated ACLs, denied, unavailable, truncated or malformed results, security changes, conflicting evidence and synthetic or ignored ownership. Never change ACLs to qualify. This exception cannot apply to production, Tuxera or other filesystems.

## Separate decisions and stop conditions

Bind each execution approval to one stage, the verified environment, reviewed build, operator UID, filesystem case, fresh nonce and expiry within two hours. Revalidate this evidence before every sensitive action, including preparation, after waiting and before detachment. Any failed check vetoes the next action.

1. **Design and implementation.** Before any run require owner approval of the exception and a reviewed test-only implementation. Synthetic negative tests must show zero mutation calls for missing or expired isolation evidence, invalid scope, changed identity, uncertain topology and failed rechecks after waits. Revision 2 cannot enforce independent stages.
2. **Preparation and topology only.** A separate case-specific approval must cover workspace and image creation, attachment, targeted observation and normal verified detachment. These operations have side effects. Bind the original private workspace and image through both receipts, virtual controller, store, synthesized container where applicable, leaf, held mount and driver as detailed below. Record H-01 evidence privately. Do not create `trials` or a marker. Require the complete pre-trial binding before normal detach, then verify detachment and retain the artifacts.
3. **Trial writes.** Only after reviewing the topology evidence and obtaining separate trial approval may a fresh case repeat the full proof and create `trials`. Recheck its identity, the external isolation record and all live evidence before each mutation, after waits and before detach. A production-qualified primitive is unnecessary for a confined experiment. Keep the conflict, sidecar, remount and recovery checks below.
4. **Abort.** On uncertainty stop, close owned descriptors and [preserve unresolved resources](#abort-and-manual-recovery). No forced detach, automatic deletion or restart.

VM isolation does not establish driver representativeness. M-04 remains open until Tuxera licensing, architecture, loading and attribution to that specific mount can be verified independently. M-01 remains open for production. No APFS result qualifies Tuxera or replaces the separately authorized physical-media assessment.

---

## Revision 2 historical record · invocation withdrawn

The following describes the unexecuted procedure and the checks retained for review. The original revision 2 document had SHA-256 `48b3ae025e25a03a708ea952389207e4842366d96a0b82d1206965c2db70d002`. Its shell launch fragments have been retired.

**Execution rejected pending review and separate owner authorization.** The tagged [harness](../internal/safecopy/volume_darwin_test.go) has only been compiled and statically checked. No image operation or mounted test has run. Ordinary private APFS directories can omit security evidence. This blocks the proposed procedure at preflight if observed on any required ancestor. Do not bypass that check.

This supersedes the unexecuted 12 December proposal (SHA-256 `06ef3fd0dfd062aa635138654ae2817ab302f704f3a0217b054065ee912f63b7`). Its nonce-only invocation, textual attachment assumptions and shell cleanup procedure are withdrawn. The [original report and remediation findings](PHASE_3_BLOCK_A_REPORT.md#engineering-and-laboratory-remediation) retain the history. There are no earlier mounted results.

### Scope and prerequisites

Use only a dedicated, controlled Darwin ARM64 host, its local APFS startup storage, a non-root account with equal real and effective UIDs, a trusted system and toolchain, Go 1.27.5, the Apple SDK, cgo and previously verified local dependencies. Keep CI disabled and exclude personal or external devices, other disk images, competing sessions, same-user writers and mount managers throughout. The owner must establish those conditions independently. The harness does not enumerate physical disks. Stop if the machine cannot be isolated. Never elevate privileges, load drivers, change preferences or redirect to another disk.

Reserve at least 4 GiB locally per active case, including overhead, or 8 GiB to retain four images. The harness checks the host descriptor for at least 4 GiB available before creating anything. Space can change. Use a new 1 GiB UDRW image per approval. Run a single case at a time.

| Case | Single format argument | Required live evidence |
| --- | --- | --- |
| `APFS` | `APFS` | `apfs` with case sensitivity known clear |
| `APFSX` | `APFSX` | `apfs` with case sensitivity known set |
| `TUXERA` | `Tuxera NTFS` | `tuxera_ntfs` with the exact active and mounted driver evidence below |
| `EXFAT` | `ExFAT` | Optional `exfat` with the same mandatory containment gates |

HFS+ is optional and outside this proposal. Direct image formatting support, activation and isolation for each case are unverified. Unsupported formats or security models are blockers. No raw formatting, substitute driver or alternative path is allowed.

### Withdrawn revision 2 invocation

The former launch used a private zsh session, umask 077, a fresh 32-character lowercase hex nonce, operator UID, case and Unix expiry. It combined creation, two attachments, trials and normal detachment under one operator-reproducible approval string. This cannot authenticate the owner, prove storage identity or authorize any revision 3 stage. Keep the private approval record outside the shell and never reuse or publish it.

The test rejects CI, root, mismatched UIDs, invalid cases, invalid or changed authorization and expiry outside the next two hours. Use a new approval for each case. A missing test, skipped test, timeout, interruption, failed check or missing private receipt supplies no pass. Keep output in an access-controlled session. Do not commit raw output.

### Internal tool arguments for review

Only the harness may issue these argument vectors. Angle brackets identify one internally derived argument each. No shell expansion or operator-supplied device, volume name or mount path is accepted. The fixed workspace is `/private/tmp/chalchi-volume-<nonce>`. Its only backing file is `fixture.dmg` and its mount directory is `mount`. The harness supplies absolute paths to both. Tools run with a fixed system PATH and C locale, a two-minute limit per call and at most 1 MiB of stdout. Malformed, oversized or ambiguous responses stop the run.

| When | Exact argument vector |
| --- | --- |
| Host and driver checks | `/usr/bin/sw_vers -buildVersion` |
| Tuxera bundle identity | `/usr/bin/plutil -extract CFBundleIdentifier raw -o - /Library/Filesystems/tuxera_ntfs.fs/Contents/Info.plist` |
| Tuxera build | `/usr/bin/plutil -extract CFBundleVersion raw -o - /Library/Filesystems/tuxera_ntfs.fs/Contents/Info.plist` |
| Tuxera activation | `/usr/sbin/kextstat -l -b com.tuxera.filesystems.tuxera_ntfs` |
| Image service before creation, before each attachment, during verification and after each detachment | `/usr/bin/hdiutil info -plist` |
| Once per fresh workspace | `/usr/bin/hdiutil create -size 1g -format UDRW -fs <format> -volname CHALCHILAB <image>` |
| Once per pass | `/usr/bin/hdiutil attach -plist -nobrowse -owners on -mountpoint <point> <image>` |
| Held mount, then individually verified topology members | `/usr/sbin/diskutil info -plist <point>` and `/usr/sbin/diskutil info -plist <receipt-bound-device-node>` |
| APFS only, container already present in both structured receipts | `/usr/sbin/diskutil apfs list -plist <bound-container-reference>` |
| Normal unmount and detach once per verified pass | `/usr/bin/hdiutil detach <point>` |

No bare device selection or global disk listing is part of this procedure. The image tool may make internal temporary attachments during creation. A failed or timed-out command may still have changed system state. [hdiutil(1)](https://keith.github.io/xcode-man-pages/hdiutil.1.html) describes attachment reuse. [diskutil(8)](https://keith.github.io/xcode-man-pages/diskutil.8.html) describes APFS physical stores and synthesized devices. Neither establishes that the expected plist keys or driver behavior will be available on this host.

### Identity, driver and effective isolation

1. Reopen the absolute host chain without following links and compare held descriptors, names, identities, mount state and security observations. Require positive ACL absence, advertised extended security and enforced permissions, local non-removable storage, stable nonzero device, FSID and UUID, and effective access. Reject union and ignored-ownership mounts. Require root-owned, searchable, non-group/world-writable `/` and `/private`. The laboratory exception for `/private/tmp` requires root ownership, exact mode 01777, the same APFS mount as `/private`, effective access and all other security checks. A sticky bit alone cannot qualify it.
2. Establish the OS build and driver **before creation**. For Tuxera require bundle `com.tuxera.filesystems.util.tuxera_ntfs` build `2027.0.1` and one unambiguous active `com.tuxera.filesystems.tuxera_ntfs` entry with `(2023.5.23)`. These are proposed pins. Repeat the checks throughout. Before any trial directory or test write require the held mount type, `FilesystemType` and `TypeBundle` all to match `tuxera_ntfs`. A package, version string or generic NTFS mount alone is insufficient. Missing per-mount attribution, different activation mechanisms or inconsistent versions require a stop. No preference changes are permitted.
3. Require an empty structured image list. Create the workspace exclusively with `mkdirat`, mode 0700. Require an empty directory owned by the operator with the expected host mount, effective access and the same security checks. Recheck before image creation. Require a single-link operator-owned regular file with mode 0600, positive size and verified security on that mount. Capture parent and image identities and the private commitment immediately. Permit size and modification/change time drift for an active image only. Check device, inode, generation, birth time, ownership, mode, flags, link count and security throughout.
4. Require no current attachments before either attach. Create or revalidate a private empty 0700 mount directory under the held workspace. Compare the fresh attach plist against the unique live image with the exact image path, no shadow and matching `system-entities`. Require one matching mounted leaf, the held `fstatfs` source and mount point, and a writable virtual volume with matching UUID, type, bundle and identifier. Require a distinct mount device, FSID and volume UUID. Verify the requested APFS case mode. Reject duplicate keys, unexpected nodes, conflicting targets and ambiguous evidence.
5. For APFS follow the leaf to exactly one synthesized container, its one matching volume UUID and one physical store. For other cases the mounted partition is the store. Follow the store's verified parent to the whole virtual disk with `BusProtocol` equal to `Disk Image` and a stable `DeviceTreePath`. Allow only verified unmounted EFI sibling slices. Every queried device must occur in both receipts. Bind controller, registry path, store, container, leaf, UUID and driver to this attachment. Recheck held mount and backing identities after the tool calls.
6. Require effective read, write and search access, trusted ownership, no group/other write, no read-only or snapshot state and no immutable, append-only or no-unlink restrictions on writable directories. Create `trials` exclusively under the verified mount on pass one. Retain its descriptor, require operator ownership and mode 0700, and verify its name, mount, effective access and ACL independently. Reject empty, present, omitted, malformed and unavailable ACL evidence. A successful read or a matching snapshot of an unsafe initial state is insufficient.
7. Repeat authorization, host, backing file, live topology, mounted driver, mount and trial checks immediately before each mutation or synchronized two-contender release, after waits and before detach. Recheck the relative chain as well. Any failed guard prevents the next mutation. Production profile validation is independent. An unknown publication capability can be investigated inside verified isolation. An explicitly unsupported primitive is excluded. Zero available primitives stops the case.

### Experiments and normal detachment

On the first attachment use only synthetic, exclusively created objects. Check the ownership marker. Test fresh and 185-second-aged `._` canaries for temporary names, final names, directories and unlink operations under each eligible strategy. After waiting, repeat the full guard before proceeding. Require unchanged identity and SHA-256 throughout. For each eligible primitive require an unchanged conflict and 100 two-contender contests. Match the sole reported winner to the final identity and digest, require an intact loser and retain one interrupted two-name hard link. No retry or fallback follows uncertainty.

Release the trial walk, renew the complete proof including the named trial directory, then close the mounted root. Use only the verified private mount point for normal detachment. Require success, an empty structured image list and fresh matching parent and image identities. Never force or retry detach. On the second attachment establish the full binding anew. Compare persistent UUID, subtype, flags, capabilities, trial identity, marker, conflicts, winners, links and canaries. Device and FSID can change between attachments. Repeat normal detachment and reconciliation. Keep the workspace and image even after success.

Record privately the visible test result, both pass outcomes, OS and driver builds, architecture, mount policy, permissions and security observations, case behavior, strategy counts, side effects, canary results, remount checks and final reconciliation. List unmeasured properties such as Unicode equivalence, driver settings and persistence explicitly. Keep raw paths, device IDs, UUIDs, approvals, commitments and tool output out of published reports.

### Abort and manual recovery

Any mismatch, lost isolation, unexpected entry affecting binding, unexpected target, permission failure, expired receipt, tool error, timeout, interruption or uncertain outcome ends the case. Stop all new operations. The test closes owned relative descriptors on return and tracked roots in reverse order on normal exit or test failure. A private status line records the last stage, unresolved attachment flag, completion flag and commitment. A hard kill or process timeout may prevent that line or cleanup. Treat missing evidence as unresolved.

1. Keep the host isolated, prevent other users from continuing this case and preserve all resources. Identify the last known stage from the private record. Pending creation may leave a directory or partial file. Pending attach or detach may leave a live mount. A completed run still leaves an image. A false attachment flag alone cannot prove detachment.
2. Match the original private image commitment logged immediately after creation against the independently retained authorization and fresh, anchored observations. The [commitment function](../internal/safecopy/lab_guard_darwin_test.go) hashes the approval followed by the workspace and image volume UUID, device, inode, generation, birth time, owner and mode in that order. It is a comparison aid. Independently recheck parent ancestry, effective security, mount, type, link count and flags. Never derive authority from visual inspection, shell variables, a filename, a label, a device number, age or a digest alone.
3. If attachment status is uncertain, require separate recovery approval and independent reconstruction of the full original-to-current image, controller, store, volume, driver and mount proof before considering any normal unmount. Without that evidence leave the resource in place and escalate to the owner for controlled host recovery. Do not rerun the test, guess a target, or force anything.
4. Before even considering removal require an independent fresh empty image-service list, no remaining mount at the expected location, the original matched receipt, the same verified private parent and image, and no unexpected children. A surviving mount directory requires its own original identity and emptiness evidence. Aborted sessions cannot pass the harness completion check. If evidence is missing, keep the objects.
5. **This proposal authorizes no deletion.** A separate owner-reviewed recovery operation would have to repeat these checks immediately before any action and guarantee exclusive control. If it cannot, retain the resources. There is no automatic workspace or image deletion and no command for deleting by path.

### Residual risks and acceptance

System tools resolve paths independently. These checks cannot make authorization, attachment, namespace lookup, publication or detach atomic. Same-user races, device reuse, automatic metadata activity, nonunique driver identifiers, tool schema drift, incomplete output, hard termination and driver caching remain risks. The synthetic binding tests cannot prove the live schemas or that activation uniquely identifies the mounted driver. If either remains ambiguous, **do not proceed**. Ordinary ACL omission is an independent blocker.

No case can approve a production profile by itself. Standard APFS, case-sensitive APFS and Tuxera NTFS remain mandatory and unmeasured. Physical media are excluded here. Final Tuxera acceptance requires its own later approval and dedicated disposable physical media for persistence and disconnect/reconnect behavior.
