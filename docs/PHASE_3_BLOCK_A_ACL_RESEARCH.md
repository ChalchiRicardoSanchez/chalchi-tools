# Block A · Darwin ACL feasibility investigation

13 December 2026 · Phase 3, v0.3.0 · Research only · Owner review pending

## Executive summary

**Keep M-01 open and preserve the current refusal on omitted security attributes.** On this Mac, an ordinary APFS directory after ACL removal, an explicitly stored zero-entry ACL and a zero-entry ACL with an inheritance flag all produced the same result through `fstatx_np` and `FILESEC_ACL`. The property was unset. Both the getter and `acl_get_fd_np` reported `ENOENT`. An anonymous pipe also produced that result. A fresh, never-populated `filesec_t` already has the same missing-property behavior.

The existing `fgetattrlist` path distinguished the two stored empty records from omission. It returned the exact flags in each record. All three paths detected the readable one-entry ACLs. Access denial and invalid descriptors produced explicit errors. **None of the candidate APIs supplied the missing positive evidence of ACL absence on an ordinary APFS object.** Combining the observations still leaves a shared source of ambiguity.

No production adapter, policy, dependencies, workflow or CLI changed. The experiment used a disposable C probe and Go test overlay. This report is the only repository addition for this investigation. The [remediation report](PHASE_3_BLOCK_A_REPORT.md#engineering-and-laboratory-remediation) remains the baseline. The [mounted-volume procedure](PHASE_3_LAB.md) stays on hold.

## What was tested

The host ran macOS 27.2.1 build 26B131 on ARM64, with Apple SDK 27.2, Apple Clang 21.0.0 and Go 1.27.5. The account was non-root with equal real and effective UIDs. No personal directory, external device or image was used as a fixture.

1. Created a new private 0700 workspace and a fresh, independently named 0700 fixture tree per run. Checked owner, mode, local APFS, absence of ignored ownership and removable flags, and the enclosing access controls. The Go volume adapter reported a valid extended-security declaration and a valid clear no-permissions capability on the APFS cases.
2. Created only synthetic objects with exclusive creation or new directory entries. Retained no-follow descriptors. Matched parent-relative names, device, inode, birth time, owner and type, plus single linkage for regular files. Compared mode, change time, size and links around stable reads. Compared successful extended stat identities, including generation and group, to the held descriptor. Verified the descriptor remained usable after each probe.
3. Established the intended state through controlled creation, successful ACL removal or addition on verified children, mode checks, inheritance on new children and explicit descriptor-based empty ACL assignment. Checked expected entry count and rights through the system listing where readable. Verified each readable entry's qualifier against Apple's [well-known Everyone identity](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/kern/kern_credential.c#L1677-L1689) in memory. Exposed no principal identifiers in output. A listing is a setup check and can use the same underlying system APIs. No second account attempted access.
4. On the same borrowed object, requested `ATTR_CMN_RETURNED_ATTRS | ATTR_CMN_EXTENDED_SECURITY` with `FSOPT_REPORT_FULLSIZE` using 4,096-byte and 32-byte buffers. Used a fresh `filesec_t`, recorded the initial property state, called `fstatx_np` and, only on success, queried and read the public properties. Called `acl_get_fd_np` separately as a comparison. Captured errno immediately after clearing it before each measured call.
5. Used a temporary `go test -overlay` test file to pass the same descriptors to the unchanged [Darwin adapter](../internal/safecopy/attributes_darwin.go) and [no-cgo fallback](../internal/safecopy/attributes_nocgo_darwin.go). Candidate calls stayed in the separate executable. A synchronized relocation between the native attribute and stat calls tested the effect of moving the original directory and putting another object at its old name.
6. Repeated the final matrix in **three fresh trees**. Each of 20 observation rows per tree had 50 normal and 10 AddressSanitizer/UndefinedBehaviorSanitizer probe iterations. These 3,600 comparisons exclude setup, the synchronized transition, Go checks and the separate leak runs. The 60 outputs for each row agreed. The three sanitized summaries were byte-identical. The no-cgo adapter returned unavailable ACL evidence and unknown capabilities in every row.

All permission changes, including the Everyone grants and writable modes, were confined beneath private ancestors. The outer tree stayed 0700. No production write was attempted. The setup never relied on a supplied destination.

### Setup and recovery observations

An early listing check expected the literal English principal name. The system rendered it differently. The final harness checked the actual qualifier and verified the rights independently of display spelling. An initial `deny readsecurity` fixture also caused named stat to return `EACCES` during cleanup. The run stopped. The 14 nodes were reconciled under the original private workspace using the exact expected tree, ownership, creation interval, modes, directory entries, repeated no-follow opens, held identities and synthetic file contents before removal. Later runs used the retained descriptor and independent directory-entry check for this case. Each cleanup removed only verified objects in child-first order and closed its handles. No matrix fixture directories remained.

## Native results by scenario

The codes in the last two columns refer to the return-value table below. `P` denotes an observed one-entry ACL. `M` denotes missing property evidence, even when the input was known to contain an empty ACL. Each row reports a measurement or explicitly identifies a synthetic case.

| Case | Intended configuration and independent check | `fgetattrlist` and Go decoder | Extended stat and ACL wrapper |
| --- | --- | --- | --- |
| 1 | 0700 directory, ACL explicitly cleared, no listed entries | Omitted, 32 bytes | M |
| 2 | 0600 regular file, ACL explicitly cleared, no listed entries | Omitted, 32 bytes | M |
| 3a | `acl_init(0)`, `acl_set_fd_np` succeeded, no listed entries | Empty, 76 bytes, flags 0 | M |
| 3b | Reopened the same empty directory on a second descriptor and matched its identity | Empty, 76 bytes, flags 0 again | M |
| 3c | Separate empty ACL with `ACL_FLAG_NO_INHERIT` set and checked before assignment | Empty, 76 bytes, flags `0x20000` | M |
| 4a | One restrictive deny for extended-attribute writes | Present, 100 bytes, deny | P, deny `0x400` |
| 4b | Removed that ACL again on the same object, verified no listed entries | Omitted, 32 bytes | M |
| 5 | One additional Everyone read grant on a private file | Present, no mutation grant | P, allow `0x2` |
| 6a | One inheritable directory deny | Present, inheritable | P, deny `0x400`, directory inheritance set |
| 6b | Child created under 6a, inherited deny verified | Present, inherited and inheritable | P, same deny plus inherited flag |
| 7 | Everyone allowed add-file and delete-child on an isolated directory | Present, mutation grant detected | P, allow `0x44` |
| 8 | 0770 directory, no listed entries | Omitted | M. Group write independently disqualifies it. |
| 9a | 01777 sticky directory inside the private enclosure | Omitted | M. Sticky mode supplies no ACL evidence. |
| 9b | 0700 child under 9a, no listed entries | Omitted | M. The writable ancestor still blocks production trust. |
| 10 | Invalid descriptor `-1` | Unavailable, `invalid_descriptor` | B |
| 11 | Duplicated descriptor, closed the duplicate and confirmed invalidity | Unavailable, `invalid_descriptor` | B |
| 12a | Successful Everyone deny of read-security, later named stat also denied | Unavailable, `access_denied` | D |
| 12b | Anonymous pipe without filesystem ACL metadata | Unavailable, `evidence_unavailable` | M despite an invalid attribute query |
| 13 | Malformed records, inconsistent claims and missing capabilities | Synthetic cases below | No malformed native input sent to libc |
| 14a | Held original directory while its name was replaced | Omitted before the move and on the held object afterward | M, stat identity remained the original |
| 14b | New directory at the prior name, different identity and one known deny | Present | P, deny `0x400` |

The read-security denial was verified by its setup result, unchanged held object and observed denial. The inaccessible entry could not be enumerated. No ACL-unsupported APFS volume was available. The pipe and an unsupported ACL type are controls for unavailable metadata and invalid type, respectively. Neither simulates a real unsupported filesystem. The additional unsupported-filesystem case used synthetic evidence.

### Return values and errno

All numbers below are local Darwin observations. Check the function's documented failure result first. Errno after success has no authority.

| Observation | `fgetattrlist` | `fstatx_np` | `filesec_query_property(FILESEC_ACL)` | `filesec_get_property(FILESEC_ACL)` | `acl_get_fd_np(ACL_TYPE_EXTENDED)` |
| --- | --- | --- | --- | --- | --- |
| M · cleared APFS ACL | 0, bit omitted | 0 | 0, valid 0 | −1, `ENOENT` (2), output stayed null | Null, `ENOENT` |
| M · either stored empty ACL | 0, bit present, count 0 | 0 | 0, valid 0 | −1, `ENOENT` | Null, `ENOENT` |
| P · readable one-entry ACL | 0, bit present, count 1 | 0 | 0, valid 32 | 0, owned ACL | Owned ACL |
| B · invalid or closed descriptor | −1, `EBADF` (9) | −1, `EBADF` | Skipped | Skipped | Null, `EBADF` |
| D · security read denied | −1, `EACCES` (13) | −1, `EACCES` | Skipped | Skipped | Null, `EACCES` |
| M · pipe | −1, `EINVAL` (22) | 0 | 0, valid 0 | −1, `ENOENT` | Null, `ENOENT` |

- Before every extended stat, the fresh property query returned 0 with valid 0 and the getter returned −1 with `ENOENT`. No failed stat was followed by consumption of its property outputs.
- Successful extended stat left errno 22 in M cases and 0 in P cases after an explicit reset. Both empty assignments returned 0 with residual errno 2. Treating these success-path values as errors would misclassify valid operations.
- `FILESEC_MODE` validity was 16 on successful stat and the value matched the stat mode. Owner and group UUID validity were 4 and 8 for P, both 0 for M. No UUID values were read out for reporting. Validity is a nonzero mask, so comparing it with exactly 1 is wrong. UUID metadata cannot establish ACL absence.
- `ACL_TYPE_ACCESS` on the valid descriptors returned null with `EINVAL`. The supported type here is `ACL_TYPE_EXTENDED`. Each retrieved one-entry ACL had `acl_size` 68, a successful first entry and −1 with `EINVAL` at the end. The locally initialized empty ACL had size 44 and the first lookup returned −1 with `EINVAL`. An iterator failure alone cannot certify emptiness.
- The common mask was `0x80000000` with a reserved `(0,0)` reference on omission. It was `0x80400000` with `(8,44)` or `(8,68)` on empty and populated responses. The 32-byte buffer reported required totals 32, 76 and 100 on success. Only the length word was used from a short response. This verifies the purpose of [full-size reporting](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/man/man2/getattrlist.2#L244-L257).

### Synthetic negative evidence

A disposable overlay exercised nine cases against the existing decoder and selector with cgo on and off. They covered truncation, omission, plain and flagged empties, unsupported and denied calls, a no-ACL marker with conflicting flags, a returned security bit with zero payload and a mutation grant. A change from the approved observation was rejected. Matching unsafe observations also produced no strategy. The empty records had distinct fingerprints. Even an explicit synthetic absence record failed selection with unknown or unsupported extended security. Existing `TestACLDistinctions`, `TestMalformedAttributes` and `TestACLCapabilityMask` additionally covered counts, layout, masks and bounds.

The native probes never produced an explicit `KAUTH_FILESEC_NOACL` record via `fgetattrlist`. The [decoder](../internal/safecopy/acl.go) requires the returned security bit, valid layout and magic, a 44-byte record with count `0xffffffff` and clear flags for that positive absence state. This remains a synthetic control. A count of zero means an empty ACL. The experiment did not construct a new production policy that merges observations.

## API comparison and ownership

The installed SDK was the authority for building this probe. Under `usr/include`, the relevant declarations are in `unistd.h` at line 761 for LP64, `sys/stat.h` at 422, `sys/fcntl.h` at 599–641, `sys/acl.h` at 152–211 and `sys/kauth.h` at 194–269. The SDK marks `fgetattrlist` available from macOS 10.6. The checked nonportable stat and filesec declarations require Darwin extensions and carry no explicit minimum version there. The installed `acl_get_fd_np(3)`, `acl_get_entry(3)`, `acl_init(3)`, `acl_free(3)` and `acl_set_fd_np(3)` manuals were checked against Apple source and actual behavior. The checked manual set did not supply a separate guarantee for missing ACL properties.

| Interface and signature | Semantics, failure and resource ownership |
| --- | --- |
| `int fgetattrlist(int, void *, void *, size_t, unsigned int)` | Existing Darwin call on a borrowed descriptor. Caller owns the request and output buffer. Zero on success, −1 with errno on error. A successful call can omit the bit or report a larger required length. Check both before decoding. |
| `filesec_t filesec_init(void)` and `void filesec_free(filesec_t)` | Allocate a fresh property container for each observation. Null on allocation failure. No descriptor is taken. Free each successfully allocated container exactly once on every exit. The container owns its internal storage. [Apple allocation and release](https://github.com/apple-oss-distributions/Libc/blob/main/gen/filesec.c#L57-L94) |
| `int fstatx_np(int, struct stat *, filesec_t)` | Borrow an open descriptor. The caller supplies stat storage and a live container. Zero on success, −1 on failure. Check identity before consuming output. Allocation, access, invalid descriptor and OS errors all block use. Passing a null container requests ordinary stat behavior. [Apple stat implementation](https://github.com/apple-oss-distributions/Libc/blob/main/sys/statx_np.c#L44-L57) |
| `int filesec_query_property(filesec_t, filesec_property_t, int *)` | Inspect container state without allocating. Zero with zero or nonzero validity. An invalid property can return −1 with `EINVAL`. The result says whether the object carries that property. It supplies no reason for omission. [Validity handling](https://github.com/apple-oss-distributions/Libc/blob/main/gen/filesec.c#L294-L329) |
| `int filesec_get_property(filesec_t, filesec_property_t, void *)` | Use correctly typed storage. Pass the address of a null-initialized `acl_t` for `FILESEC_ACL`. An unset property returns −1 with `ENOENT`. Invalid selectors and copy errors can also fail. A successful real ACL copy requires its own `acl_free`. Never interpret an error, null or non-object marker as absence. [Getter and copy](https://github.com/apple-oss-distributions/Libc/blob/main/gen/filesec.c#L96-L180) |
| `acl_t acl_get_fd_np(int, acl_type_t)` | Borrow the descriptor. Returns an independent working copy or null with errno. Release a real copy with `acl_free`. Error categories include invalid descriptor or type, denied access, unsupported retrieval and allocation failure. The observed missing-property `ENOENT` needs its own interpretation. [Apple manual](https://github.com/apple-oss-distributions/Libc/blob/main/posix1e/acl_get.3#L76-L132) |
| `ssize_t acl_size(acl_t)` and `int acl_get_entry(acl_t, int, acl_entry_t *)` | Size describes the external representation. Reject a negative size. Entries are borrowed from the parent ACL. Darwin returns 0 when it supplies an entry and −1 on failure. End-of-iteration and invalid usage can both report `EINVAL`. Bound iteration and validate count separately. [Entry implementation](https://github.com/apple-oss-distributions/Libc/blob/main/posix1e/acl_entry.c#L108-L137) |
| `int acl_get_tag_type(acl_entry_t, acl_tag_t *)` and `int acl_get_permset_mask_np(acl_entry_t, acl_permset_mask_t *)` | Borrow an entry and write caller-owned scalar outputs. Zero on success, −1 on failure such as an invalid entry. The mask getter is annotated for macOS 10.7 and later. [Permission mask manual](https://github.com/apple-oss-distributions/Libc/blob/main/posix1e/acl_get_permset_mask_np.3) |
| `int acl_get_flagset_np(void *, acl_flagset_t *)` and `int acl_get_flag_np(acl_flagset_t, acl_flag_t)` | The first returns 0 with a borrowed flag set or −1. The second reports 1 or 0 for a valid query, with −1 on failure. Do not free a borrowed flag set separately. [Flag implementation](https://github.com/apple-oss-distributions/Libc/blob/main/posix1e/acl_flag.c#L77-L98) |
| `void *acl_get_qualifier(acl_entry_t)` and `int acl_free(void *)` | A successful qualifier lookup yields a separate allocation. Null is failure. Free each qualifier and each owned ACL exactly once. Check the zero release result. Keep borrowed entries and flag sets within the parent lifetime. [Qualifier manual](https://github.com/apple-oss-distributions/Libc/blob/main/posix1e/acl_get_qualifier.3#L57-L79) and [release implementation](https://github.com/apple-oss-distributions/Libc/blob/main/posix1e/acl.c#L47-L55) |
| Fixture-only `acl_t acl_init(int)`, `int acl_add_flag_np(acl_flagset_t, acl_flag_t)` and `int acl_set_fd_np(int, acl_t, acl_type_t)` | Initialize caller-owned empty storage or fail with null. Flag addition and descriptor assignment return 0 or −1 with errno. Check failures, including invalid input, permission errors and unsupported operations. The caller retains the ACL and descriptor. [Initialization manual](https://github.com/apple-oss-distributions/Libc/blob/main/posix1e/acl_init.3) and [assignment manual](https://github.com/apple-oss-distributions/Libc/blob/main/posix1e/acl_set.3) |

`FILESEC_RAW_ACL` does not appear in this SDK. The similarly named `FILESEC_ACL_RAW` and `FILESEC_ACL_ALLOCSIZE` are explicitly [private to the implementation](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/sys/fcntl.h#L659-L661). Neither was queried or set by the probe. No private API, direct syscall number or private structure access was used.

### Why agreement cannot prove absence

1. The published [Libc wrapper](https://github.com/apple-oss-distributions/Libc/blob/main/posix1e/acl_file.c#L66-L84) creates a filesec object, calls `fstatx_np` and gets `FILESEC_ACL`. The wrapper and explicit calls share an implementation. Repeating the request helps detect change but adds no independent authority.
2. The SDK layout assertions passed for both architectures. `sizeof(struct kauth_filesec)` is 68 bytes, the first ACE begins at byte 44 and each ACE occupies 24 bytes. The [XNU representation](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/sys/kauth.h#L574-L644) includes space for one entry in the C structure. The serialized zero-entry record uses only 44 bytes. [Extended stat copyout](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/kern/kern_descrip.c#L5298-L5325) reports the actual copy size. The published [Libc conversion](https://github.com/apple-oss-distributions/Libc/blob/main/sys/statx_np.c#L177-L204) checks against the full structure size before populating security properties. A smaller result and an explicit no-ACL marker can both leave the ACL property unset. This is consistent with the observed 44-byte versus 68-byte split. It is a source-based explanation, without a claim that the installed binaries exactly match the published branch.
3. Both [extended vnode stat](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/vfs/vfs_vnops.c#L1453-L1462) and [attribute retrieval](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/vfs/vfs_attrlist.c#L3239-L3247) use vnode metadata. [Stat construction](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/vfs/vfs_vnops.c#L1549-L1581) can synthesize a no-ACL marker. [Attribute packing](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/vfs/vfs_attrlist.c#L1945-L1959) includes the security bit only when the requested ACL data is available for packing.
4. [VFS fallback](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/vfs/kpi_vfs.c#L2702-L2738) can represent missing security data as a null ACL. Its [extended-attribute reader](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/vfs/kpi_vfs.c#L2439-L2525) can also ignore invalid records. This illustrates information loss before user space. No corrupt on-disk record was created and the experiment did not establish which fallback paths this APFS build uses.

### Build, cgo and resource checks

- Both `arm64` and `x86_64` slices of the standalone C probe and layout check compiled and linked against the SDK with `-mmacosx-version-min=13.0` and strict warnings. Only ARM64 executed. The SDK exposes the descriptor stat call through its Darwin inode-width alias. Use the header declaration and let the compiler select the symbol. Neither this build nor source inspection establishes execution on Intel or macOS 13.
- The current cgo boundary remains the single bounded `fgetattrlist` call. Any future separately approved probe should keep filesec and ACL objects in C, use one synchronous call, immediately save failure errno, release owned objects before returning fixed scalar evidence, and never retain Go pointers or the descriptor. No candidate cgo adapter was built. The no-cgo and unsupported-platform paths remain unchanged.
- Repeated comparisons checked caller descriptor usability, before/after descriptor counts in slots 0–255 and balanced object release. The sanitizer runs reported no findings. Apple `leaks --atExit` on the standalone probe reported **zero leaks and zero leaked bytes** for four separate runs of 250 observations each, covering cleared, empty, populated and access-denied cases. This is bounded evidence. The first restricted leak check timed out. The rerun inspected only the launched probe.
- `gofmt -l .`, `go mod verify` and `go vet ./...` passed. The first restricted full test run failed in the loopback proxy and TLS suites. The rerun with local listener access passed all seven packages with cgo enabled and disabled. The cgo JSON run recorded 68 top-level tests and four seed suites, with no skips or failures. Two shuffled Safe Copy race iterations passed. `FuzzACL` passed 1,035,206 executions in ten seconds with two workers. The overlay-only negative checks passed in both cgo modes.
- With cgo disabled, all-package builds and Safe Copy test compilation passed for Darwin, Linux and Windows AMD64. No other platform was executed. No remote CI result is claimed. No mounted test or historical script ran. There was no change to Tuxera settings, no subsequent block work, commit, push or tag.

## Trust policy and implementation decision

For v0.3.0 retain the existing [six-state contract](SAFE_COPY.md#security-evidence). A structurally valid explicit absence record can satisfy the ACL check only. Preserve refusal for a missing bit, zero-length payload, unsupported query, missing property, invalid structure, contradictory results, denied access, and every nonempty ACL. Keep both empty forms blocked. The current decoder preserves flag changes in its fingerprint but exposes no separate authorization for flags. A zero entry count alone cannot establish equivalence with ordinary absence.

Recognize ownership, enforced permissions, effective access, mode and file flags independently. Require an unchanged, trusted ancestor chain, eligible subdirectory, continuous mount identity, known driver and applicable reviewed capability evidence before any future write decision. Refuse synthetic or ignored ownership. A writable sticky parent still fails production eligibility, including for a 0700 child. This research grants no laboratory exception. Neither an ACL query nor a private-mode fixture validates publication safety.

**New production API approvals recommended now — none.** Leave `attributes_darwin.go`, `attributes_nocgo_darwin.go`, `acl.go`, `root_darwin.go` and `safety.go` unchanged. There is no justification for integrating `fstatx_np`, `filesec_init`, `filesec_query_property`, `filesec_get_property`, `filesec_free` or `acl_get_fd_np` as a positive absence fallback. A separate public API or a documented guarantee about omission would need independent review. There is no case for a general ACL evaluator in this milestone.

### Next authorization to consider

Authorize a **test-only regression change** if the owner wants the newly reproduced cases retained in the repository. The proposed scope is limited to the following files.

| Expected file | Proposed regression |
| --- | --- |
| `internal/safecopy/acl_test.go` | Encode the observed 32-, 76- and 100-byte responses. Distinguish omission, retained flags on an empty ACL and populated records. Preserve denial on short, contradictory and unsupported evidence. |
| `internal/safecopy/attributes_darwin_test.go` | Verify clear → deny → clear, explicit empty and flagged empty after reopen, and denial of security reads in private fixtures. Require an identity-preserving cleanup path before creating the denial fixture. |
| `internal/safecopy/safety_test.go` | Prove that changed and initially unsafe evidence never selects a strategy, even with a matching synthetic profile. Preserve sticky-parent and capability vetoes. |
| `internal/safecopy/testdata/acl_fixture.c`, if needed | Keep any future fixture preparation helper outside the package build. Restrict it to verified test-owned descriptors. No production binding or new dependency. |

The only additional native calls that would need explicit approval for that optional empty-fixture helper are `acl_init`, `acl_get_flagset_np`, `acl_add_flag_np`, `acl_get_flag_np`, `acl_set_fd_np` and `acl_free`. The proposed synthetic tests require none. Retaining the full comparison harness would be a separate decision. No implementation is part of this report.

To revisit positive eligibility, first seek a supported and version-bounded Apple guarantee distinguishing a genuinely absent ACL from unreturned or discarded metadata. A narrower future review could examine a positively returned, flag-free empty record on its own merits. That would still leave ordinary omission unresolved. Never create or clear ACLs on real destinations as a workaround. Do not generalize these APFS observations to Tuxera NTFS.

## Status of all original findings

The classifications concern engineering evidence. The previously resolved items retain their scope. The listed ordinary regression suites ran again during this investigation.

| ID | Status | Supporting evidence and remaining dependency |
| --- | --- | --- |
| H-01 | PARTIALLY RESOLVED | `TestToolPlist` and `TestSynthesizedVolumeBinding` reject inconsistent synthetic topology. Live backing-file and controller attribution remains unverified. ACL isolation also prevents proceeding to trials. |
| H-02 | RESOLVED | `TestLaboratoryGate` rejects 23 unsafe inputs with zero mutation calls. `TestRecheckAfterWait` checks expiry. The guard remains effective when ACL evidence is unavailable. |
| H-03 | RESOLVED | `TestLaboratoryReconciliation` rejects changed parent or resource identities and missing receipt or detachment proof. No automatic image deletion path exists. |
| M-01 | PARTIALLY RESOLVED | The six decoder states and error paths are covered. Cases 1–3, 4b and 12 demonstrate the remaining ambiguity. This is the direct ACL blocker. |
| M-02 | RESOLVED | `TestRelocatedRelativeChain` detects movement, replacement, preserved leaves and symlinks. Case 14 illustrates why a stable descriptor alone is insufficient. |
| M-03 | RESOLVED | `TestPrivatePublicationPrimitives` and `TestOtherOccupiedNames` verify candidate identity, digest, result, conflicts and uncertainty for both primitives. |
| M-04 | PARTIALLY RESOLVED | `TestTuxeraEvidence` and `TestDriverBoundVolume` reject ambiguous synthetic drivers. Live Tuxera attribution remains independently unverified. ACL clearance is also required before any trial writes. |
| M-05 | RESOLVED | `TestLaboratoryReconciliation` checks abort state, closure, repeated cleanup and retained evidence. The separate research probe also passed the bounded resource checks above. |
| L-01 | RESOLVED | `TestPrivateSidecars` checks eight fresh identity and digest canaries across both primitives. Real aging and remount behavior remain empirical work. |
| L-02 | RESOLVED | `TestRootRoleAndStickyMode` rejects observation-only and volume roots and writable sticky ancestry. Cases 8 and 9 show why ACL observations cannot decide the mode question. |

Seven findings remain resolved and three partially resolved. M-01 directly blocks the proposed absence rule. Resolving it alone would leave H-01 and M-04 open. Laboratory execution remains rejected. Mandatory APFS, case-sensitive APFS and Tuxera filesystem feasibility, owner acceptance of Block A and formal Phase 3 acceptance are all pending.

## Conclusion

**NOT FEASIBLE — preserve fail-closed behavior and propose alternatives.** The evaluated public interfaces cannot reliably convert an omitted security attribute into confirmed ACL absence. Retain the existing adapter, preserve the negative evidence in regression tests under separate approval and seek a documented positive guarantee before considering a production change.
