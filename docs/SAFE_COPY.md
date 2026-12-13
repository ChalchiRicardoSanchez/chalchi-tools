# Safe Copy safety and architecture contract

Phase 3 is under development as one milestone, v0.3.0. Only Block A engineering has implementation approval. The [engineering report](PHASE_3_BLOCK_A_REPORT.md) separates observations from open feasibility questions. This document also records requirements for future work.

| Block | Stages | Boundary |
| --- | --- | --- |
| A | 3.1–3.2 | Decisions and risk assessment, identities, Darwin read-only observations, deterministic policy and isolated experiments. [Image trials](PHASE_3_LAB.md) require separate consent. |
| B | 3.3–3.4 | Future inventory, mapping, collision handling, untrusted manifest input and read-only verification |
| C | 3.5–3.6 | Future transfer, exclusive publication, reconciliation, retry and explicit manifest output |
| D | 3.7–3.8 | Future command and report integration, measurement, external media tests and owner acceptance |

Each later block needs its own approval. Require standard APFS, case-sensitive APFS and Tuxera NTFS for acceptance. exFAT and HFS+ are optional. Final Tuxera acceptance additionally requires a separately authorized, dedicated disposable physical external medium. No user drive is a fixture.

## Threat model and refusal conditions

Protect originals, existing destination entries, unrelated sidecars and private data. Expect malformed inputs, collisions, replacement, concurrent writers, movement of directories, changed permissions, disconnection, stale identities, failed or ambiguous system calls and cancellation. Assume a functioning kernel, a correctly identified driver with independently established behavior, trustworthy accounts controlling relevant trees and no hostile process sharing their credentials. Identical credentials, privileged interference, kernel or driver defects, hardware failure and unreported filesystem behavior can defeat checks. No snapshot or power-loss guarantee is implied.

| Risk | Required response |
| --- | --- |
| Critical · clobber, wrong mount, escape, identity loss or uncertain publication | Stop writes, preserve ambiguous names and report uncertainty. Never retry by another primitive. |
| High · untrusted ownership, ACL, permissions, equivalence rules or AppleDouble behavior | Refuse the affected write before creation, including directory creation and export. |
| High · changed source, changed temporary bytes or failed final digest | Withhold success. Preserve existing and uncertain entries. Stop if the safety boundary is lost. |
| Operational · stable destination content conflict | Leave it intact. Continue independent work only while the trust and failure limits hold. Report incomplete status. |

### Descriptor and identity rules

1. Require an existing destination root. Reject filesystem roots, overlapping or aliased trees in either direction, invalid components and linked ancestors. Walk an absolute clean path from `/`, one component per `openat`. Use `O_DIRECTORY` for directories, `O_NOFOLLOW` on every open and `fstatat(AT_SYMLINK_NOFOLLOW)` on names. Compare against `fstat` before consuming observations. Refuse special nodes. A precheck and nonblocking open reduce exposure to a substituted FIFO. A substituted device may still have open-time effects. [Darwin open semantics](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/man/man2/open.2) and [Go Root behavior](https://pkg.go.dev/os#Root) explain why a single final-component or containment check is insufficient.
2. Block A retains a root descriptor and snapshots its ancestors. Reopen the original chain, check each component and compare the held descriptor. Relative inspection starts from that anchor, rejects mount transitions and revalidates the root before and after the walk. A directory descriptor survives relocation. It cannot prove continued placement. Future operations must also recheck each descendant chain and parent where used, including after any wait. Reject a lost or changed binding.
3. Compare device, inode, generation, birth time, type, ownership, mode and flags. Compare regular-file link count, size, modification and change times too. Ignore incidental directory child-count, size and timestamp changes. Future readers must bracket reads with checks on both the opened file and its name. Signals can be coarse, absent or reused. Hash content independently.
4. Bind the live target to device, filesystem ID, filesystem type and subtype, volume UUID, flags and extended flags using descriptor queries. Compare capability observations again. A label, mount path, BSD node or UUID alone cannot pin a mount. Device numbers can be reused and a remount can evade observation between checks. Treat missing identity as insufficient for authorization. A remount requires a new preflight.
5. For a destination require effective read/write/search access, owner control, expected file flags and trustworthy ancestors. Reject group or world write, even on sticky parents under this conservative production policy. Only root or the effective user may own ancestors. Reject ignored ownership, remote or union mounts, read-only or snapshot destinations and filesystems without permissions. A successful access query alone cannot rule out other writers. Reject nontrivial ACLs and absent, oversized or ambiguous ACL evidence. An omitted security attribute can occur on ordinary private directories. It cannot establish trust under this policy. See [XNU attribute packing](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/vfs/vfs_attrlist.c#L1945-L1959).
6. Keep paths, identifiers, names, raw errors and driver output out of persistent diagnostics and fixtures. Use fixed reasons. Read-only inspection may report observations for an untrusted target. Such results carry no write authority.

### Capability and strategy policy

Read [Darwin volume attributes](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/man/man2/getattrlist.2) in separate requests from security attributes. Check length, returned groups and corresponding format or interface validity mask before reading each bit. Preserve the distinction between a valid clear bit and an invalid bit. Evaluate case sensitivity, case preservation, absence of permissions, extended attributes, hard links and exclusive rename independently.

| State | Meaning |
| --- | --- |
| `unknown` | Missing, unparseable or invalid evidence, including the non-cgo query path |
| `declared` | Valid set bit for that property. A declaration of no permissions is a reason to reject. |
| `unsupported` | Valid clear bit for the property, or no adapter for the requested operation |
| `unsafe` | Failed trust check, changed binding, contradiction, rejected profile or uncertain outcome |
| `validated` | Exact reviewed evidence for a declared strategy on an unchanged, trusted target |

The selector checks the approved and current directory and mount. Evidence must match type, subtype, all observed flags and capabilities, driver identity and build, OS build, architecture, driver options and security assumptions. Options must cover ownership and ACL behavior, AppleDouble and streams, character translation, normalization, cache and sync policy. A future trusted adapter must establish those values on the live target. Unknown settings block selection. Evidence needs a review reference for each strategy. A contradictory matching review vetoes the profile irrespective of record order.

Block A contains **zero production validation records**. Only tests construct positive examples. No settings, environment, lab switch, manifest, successful primitive test or user confirmation can validate a profile. Changes require a new review. CI and laboratory runs cannot grant write authority.

### Future publication and temporary files

- Choose before transfer. Prefer [`renameatx_np` with `RENAME_EXCL`](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/man/man2/rename.2) only with reviewed no-clobber evidence. Reject aliases, including same-vnode case-only renames. [XNU has special handling for equivalent names](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/vfs/vfs_syscalls.c#L8992-L9016). Never use ordinary rename, swap or a check followed by replacement.
- Allow [`linkat`](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/man/man2/link.2) with flags zero only as an independently validated choice on the same mount. Confirm a single owned regular name before linking, two names for the same inode after success, then one after a separately safe removal. Interruption may leave both names. Inspect both before any further action. Keep the strategy fixed. Uncertainty never permits a switch or blind retry.
- Future temporary creation requires a private random name, exclusive creation, mode 0600, an anchored trusted parent and verified new identity. Retain ownership evidence in memory. Confirm source stability, stream SHA-256, check writes, sync and close failures, independently reopen and hash the temporary file. Recheck name, identity, link count and change signals immediately before publication. Another writer can alter verified bytes. Independently reopen and verify the **final SHA-256** after publication. Immediate verification cannot prove persistence after remount.
- Require stable ancestors, mount, trusted parent, operation provenance, a matching descriptor and name, expected type, identity and link state before even considering removal. [`unlinkat`](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/man/man2/unlink.2) has a residual name substitution window after validation. Where exclusive control or safe removal cannot be established, leave the entry and report unresolved cleanup independently of publication status. Never remove a source, conflict, unknown orphan or an uncertain final file.
- The kernel or driver may create, move or remove `._` entries during create, mkdir, rename and unlink. Excluding sidecars from inventory cannot protect these names. Require evidence for fresh and aged canaries, native attributes and driver settings before any destination mutation. Refuse ambiguous interactions. See [XNU sidecar handling](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/vfs/kpi_vfs.c#L4383-L4468) and [rename handling](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/vfs/kpi_vfs.c#L4915-L5005).

## Future CLI and read-only boundary

Follow the [CLI examples](CLI_SPECIFICATION.md#future-commands). Use repeatable `--source` and one `--destination`. Reject positionals and `--dest`. Defer the picker. Preserve language, config, logging and JSON contracts. Never prompt with JSON or without an interactive terminal. Require a positive interactive confirmation or `--yes` for copy. Confirmation cannot bypass validation.

| Mode | Required inputs and constraints |
| --- | --- |
| Copy / content-based resume | One or more sources. Optional explicit `--manifest-out`, `--yes`, delay and retry overrides. No manifest input. |
| `--dry-run` | Sources and destination. No confirmation, transfer overrides, manifest I/O or verification-only flag. |
| `--verify-only` | Destination and sources or `--manifest-in`. With both references require agreement. No output manifest, confirmation or transfer overrides. |

Both read-only modes prohibit application-controlled mutations, even outside the destination. No temporary files, directory creation, persistent logs, history or write probes. Reads can affect access times, caches and driver state. Return exit 2 for misuse, 1 for operational failure or incomplete work, 0 for complete success. Honor signal exits below.

Preserve each source folder name and relative hierarchy, including empty and excluded-only directories. Default exclusions include `.DS_Store` and AppleDouble files. Reject special nodes and untrusted paths. Preserve file modification times where supported. Report missing metadata support, with no promise to reproduce ACLs, ownership, resource forks or extended attributes.

### Integrity and resource limits

Treat imported manifests as untrusted. Permit a single strict versioned JSON document, regular file only. Validate UTF-8, schema, integer ranges, SHA-256 encoding, object keys including duplicates, trailing input, entries and parent types. Reject absolute, empty, dot, dot-dot, NUL, malformed and ambiguous relative components, path escapes, symlinks and mount crossings. Detect duplicates, file/directory prefix conflicts and equivalent names across all roots before writing. Compare normalized names, apply full case folding as appropriate and normalize again. Validate actual filesystem and driver equivalence separately. Refuse unresolved cases. `x/text` is deferred until B.

An input manifest can authorize no creation, replacement or deletion. Verification without sources establishes agreement with a trusted reference. A hash cannot authenticate the reference. Rehash every listed file and check listed directories. Exhaustive detection of unexpected entries is deferred.

For explicit export require complete verified results, a new private regular file and a pre-existing trusted parent outside every source and destination. Revalidate identity, containment, mount and exclusive publication under the same rules. Reject aliases and existing output. Keep relative paths private. Never export by default or silently truncate. Use the same schema and bounds in both directions, including encoded byte size, before publishing.

| Initial design limit | Value |
| --- | --- |
| Encoded manifest | 64 MiB |
| Combined file and directory entries | 100,000 |
| Source roots | 128 |
| Relative path | 128 components and 4,096 bytes |
| JSON depth | 8 levels |
| Inventory accounting | 128 MiB |
| Reusable transfer buffer | 1 MiB |
| Cancellation reconciliation | One pass with a cooperative two-second budget |

Charge before allocation, account for names, keys, entries and indexes, and fail closed before mutation on overflow or excess. These are initial limits for measurement. Runtime, allocator and kernel overhead preclude an absolute resident-memory bound.

### Retry and cancellation

Use one sequential writer. Keep schema 1 defaults. Experimental 250ms pacing applies only between eligible transfers, skipping existing verified files and the final operation. Allow explicit zero delay and zero retries. Three retries mean four attempts with 1s, 2s and 4s waits. Bound arithmetic and reject overflow. Revalidate after every wait. Retry only classified transient failures with proven safe state. A stable conflict is not retryable. Stop after three consecutive failed files or immediately on a safety failure.

Keep existing CORE and NET cancellation behavior. Future copy integration must preserve a typed partial report before the generic cancellation path discards results. Stop scheduling, waiting and retrying on cancellation. Retain completed, pending, failed and uncertain outcomes separately from unresolved cleanup. Permit at most one local reconciliation pass on the in-flight item, checking a two-second cooperative deadline between calls. No full inventory, unbounded rehash, recovery loop or new publication. Leave uncertainty explicit on expiry. SIGINT returns 130 and Unix SIGTERM 143. Blocking kernel calls and forced termination can defeat timely reporting.

## Block A remediation · 13 December 2026

This addendum governs the current implementation where the original design above described a future check. The [engineering evidence](PHASE_3_BLOCK_A_REPORT.md#engineering-and-laboratory-remediation) and [laboratory proposal](PHASE_3_LAB.md) have separate acceptance gates.

### Security evidence

The volume must independently declare `VOL_CAP_INT_EXTENDED_SECURITY` with a valid mask. Extended attributes alone say nothing about ACL support. Effective access for the caller, owner, mode, immutable state, enforced permissions and trust in other principals are separate questions. The adapter borrows the descriptor for a synchronous `fgetattrlist` call with `FSOPT_REPORT_FULLSIZE`. It bounds the response, validates returned groups and uses fixed diagnostic causes.

| ACL observation | Meaning | Effect on trust |
| --- | --- | --- |
| `ACLAbsent` | Explicit, structurally valid `KAUTH_FILESEC_NOACL` with no ACEs and clear flags | Satisfies only the ACL check |
| `ACLEmpty` | Valid security record with zero entries | Refuse under the current policy |
| `ACLPresent` | Valid supported ACEs | Refuse even for deny-only or inherited ACLs |
| `ACLOmitted` | Successful response omitted the requested security bit | Unavailable evidence |
| `ACLUnavailable` | Unsupported query, invalid descriptor, access denial or other failure | Unavailable evidence |
| `ACLMalformed` | Bad mask, offset, layout, length, count, flags or truncated record | Unavailable evidence |

A zero-length reference with the security bit set is invalid. A reserved empty reference without that bit is omission. Neither proves absence. The decoder identifies inherited and inheritable entries, denials and potential mutation grants, including write, append, deletion, child replacement, metadata and ownership changes. It does not simulate principal membership or ACL ordering. A transient fingerprint detects changed security records. Never expose principals or raw security bytes. Ignored or synthetic ownership and group/world-writable sticky ancestors remain disqualifying in production.

### Inspection and eligibility

Keep every component descriptor and observation for a relative walk of at most 128 components and 4,096 bytes. Recheck the absolute anchor, re-observe each retained object, compare its no-follow name under the retained parent and validate the anchor again. Compare ACL, access, capabilities and mount state along with object identity. Close the walk on every return. The caller retains the root until explicitly closed.

Only an absolute root with a complete mount matching its immediate parent is a `SubdirectoryRoot` candidate. A transition is a `VolumeRoot`. Missing evidence and relative observations remain `ObservationOnly`. The selector refuses both latter roles, even with matching synthetic validation records. A candidate still needs positive trust and independent profile evidence. No approved profiles exist. Concurrent relocation after a check, change and restoration between observations, and interference by a same-user process remain possible.

### Test boundaries

Private contests retain both candidate names, initial identities and SHA-256 values, individual results and the observed destination and surviving source. Require exactly one success matching the destination and one intact conflicting candidate. Both exclusive rename and hard link trials compare existing AppleDouble canary identities and content. A failure or uncertain result terminates the experiment.

The separately tagged harness requires a fresh, time-bounded operator decision, verified host tree, original image identity, corroborated virtual topology, effective driver, private trial directory and positive security evidence. A laboratory exception for a controlled sticky host parent never enters production policy. Unknown primitive declarations may be investigated only after independent containment checks. Missing containment blocks the next mutation. Fresh checks are mandatory after waits. The test retains the image and workspace even on success. Recovery requires independent identity and detachment proof and a separate decision. There is no production cleanup implementation.
