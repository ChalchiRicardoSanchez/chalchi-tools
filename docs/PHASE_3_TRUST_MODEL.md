# Safe Copy v0.3.0 filesystem trust decision

**Proceed with option E.** The approved scope covers internal, read-only Block B development while Block A stays open. Keep the production write policy unchanged. No broader production write rule is defensible on the available evidence. No publication profile qualifies. The [revision 3 laboratory](PHASE_3_LAB.md) is a design only. Laboratory execution, Block C, Block D and the public copy command remain blocked within the single v0.3.0 milestone.

## Why preflight stalls

Revision 2 requires positive ACL absence even to prepare a private workspace. The [Darwin measurements](PHASE_3_BLOCK_A_ACL_RESEARCH.md#return-values-and-errno) distinguish an omitted security attribute from a returned empty ACL, including one with inheritance flags. Ordinary private APFS directories can return the omission. Successful stat, mode 0700 and repeated observations cannot establish absence. The evaluated `fstatx_np`, `filesec` and `acl_get_fd_np` paths share underlying behavior and can lose those distinctions. `ENOENT` is inconclusive. No new production native APIs are approved.

| Option | Decision and evidence needed |
| --- | --- |
| A. Positive absence | Retain for production. It can block ordinary APFS destinations and the entire revision 2 laboratory. Absence alone cannot establish ownership, identity or exclusive publication. |
| B. Flag-free empty ACL | Reject for now. A valid zero-entry, zero-flag record is distinguishable from omission and flagged empties. Acceptance would require reliable per-build evidence of effective rights and inheritance on existing and newly created objects. Never change ACLs to qualify. |
| C. Bounded evidence | Reject for production. Even a pinned filesystem, enforced ownership, restrictive mode, declared extended security and stable descriptor observations cannot exclude an unobserved grant or a principal able to replace a child at an ancestor. |
| D. Independent isolation | Design only. External control of all writers could contain synthetic experiments despite a narrowly specified APFS omission. A disposable label supplies no such evidence. |
| E. Separate read-only development | Adopt. Verify actual read access, containment and identity independently of eligibility to publish. Require regression coverage for refusal and zero application writes. |

## Three contracts

**Read-only.** Limit [Read](../internal/safecopy/read.go) to inventory, mapping, collision checks and SHA-256 comparison under explicit existing roots. Treat a bounded manifest as untrusted input with no authority to select roots. Require effective read and search access as needed. Ownership and ACL observations inform future write eligibility. Positive absence and write access are unnecessary for reading. Reject escapes, overlap, symbolic links, special nodes and unauthorized mount crossings. Denied reads or lost identity prevent complete verification. Create no directories, temporary files, logs or exports. System metadata may change on access. Agreement covers the compared entries only. It confers neither manifest authenticity nor write permission.

**Laboratory proposal.** Before preparation, independently verify an exclusive disposable host or VM, private storage, a single non-root operator and exclusion of personal volumes and competing writers. Only the [specified stable APFS omission](PHASE_3_LAB.md#proposed-apfs-only-exception) on the approved build and case could pass under those controls. Preserve `ACLOmitted` and every other veto. Bind workspace, image, live topology, driver and held descriptors before confined synthetic trials. Recheck after waits and before each mutation or detach. Preserve uncertain resources. Capability experiments need no production profile. Isolation proves nothing about Tuxera licensing, architecture, loading or driver behavior.

**Production.** Require trusted owners and ancestors, enforced permissions, restrictive modes, effective access, declared extended security and positive `ACLAbsent` throughout the write boundary. Reject inherited grants, untrusted writable parents, ignored ownership, empty, present, omitted, malformed, unavailable or contradictory evidence. Runtime observations include device, FSID, UUID, subtype, mount flags and security fingerprints. Independently require an exact validated OS, architecture, filesystem, driver and mount profile covering naming, side effects and the chosen primitive.

## Mandatory invariants and limits

These are requirements for any future transfer. There is no production transfer path.

- Prevent accidental overwrite and source deletion. Bind source and destination names to held descriptors and verify the entire chain and mount identities. Reject unauthorized traversal. Verify source, temporary and published content independently with SHA-256.
- Require validated exclusive publication by `RENAME_EXCL` or independently validated `linkat`. Never fall back to ordinary rename, retry uncertain publication or automatically remove unidentified objects.
- Detect ordinary concurrent changes by comparing names, identities, mount state and security observations around operations and after waits. Stop on drift. A held directory can move, checks can race and a scan supplies no atomic snapshot.
- Exclude untrusted local writers from the write boundary. Assume cooperative same-credential processes, trusted administrators, kernel and drivers. Hostile peers, root, malicious drivers and kernel defects can defeat observations. Digest agreement cannot guarantee durability through hardware failure or power loss.

## Remaining evidence and approvals

Seven findings remain resolved. All three below are **partially resolved**. No live laboratory evidence was collected for this decision.

| Finding | Available without a mounted trial | Outstanding evidence |
| --- | --- | --- |
| H-01 | Synthetic attachment and topology checks | Live agreement of both receipts, backing image, virtual controller, store, applicable container, leaf UUID and held mount across attachments. |
| M-01 | Six ACL states and negative APFS controls | Reliable positive absence for production or a separately approved rule supported by independent evidence. Laboratory isolation cannot close this finding. |
| M-04 | Synthetic driver checks. Targeted bundle and activation queries could establish candidate versions. | Attribute the effective driver to the specific live mount. APFS evidence cannot qualify Tuxera. |

Keep [TestACLResearchWriteVeto](../internal/safecopy/acl_test.go) for omission, both empty forms, grants, inherited denial, truncation, unsupported and denied responses, and changed fingerprints. Pair it with relocation, mount substitution, denied reads and read-only omission cases. Synthetic fixtures suffice. A native fixture using `acl_init`, `acl_get_flagset_np`, `acl_add_flag_np`, `acl_get_flag_np`, `acl_set_fd_np` and `acl_free` would require separate approval.

**Owner decisions still required.** Approve the laboratory exception and reviewed test-only implementation before any run. Authorize preparation and topology observation separately from trial writes. Require explicit approval for any production rule change, representative physical-media testing, Block A acceptance and subsequent transfer work. Block C requires the safety evidence even if read-only development succeeds.
