# Deferred owner decisions

The owner accepted [Phase 1](PHASE_1_REPORT.md) and [Phase 2 at v0.2.1](PHASE_2_REPORT.md#phase-2-acceptance). Phase 3 is under development. Each later milestone needs separate acceptance. No destructive capability is authorized by a configuration key.

| Milestone | Decision still needed |
| --- | --- |
| Safe Copy | Review Block A engineering, separately authorize disposable image trials and assess evidence per profile. Require distinct approvals for B, C and D and a dedicated disposable physical Tuxera medium for final acceptance. Measure pacing and memory budgets. |
| .NET | Eligible project outputs, exclusions, active-build evidence and authorization for removal |
| System cleanup | Approval per operation, including SDK, AVD, Flutter cache and Docker volume changes, settings import and history |
| Mobile | Artifact classification, release exceptions and approval per ecosystem |
| Diagnostics through release | Supported capabilities and platform evidence, export compatibility, treatment of historical workstation defaults, third-party notices, signing, notarization and distribution ownership |

The owner approved MIT attribution as recorded in [LICENSE](../LICENSE). Preserve dependency notices when distributing artifacts.

## Phase 3 decisions

Keep a single v0.3.0 milestone. Approval covers stages 3.1 and 3.2 engineering only. Standard APFS, case-sensitive APFS and Tuxera NTFS are mandatory. exFAT and HFS+ remain conditional. Preserve empty and excluded-only directories. Use explicit paths and opt-in manifests. Require a trusted destination, exclusive publication and a final independent digest. Preserve ambiguous temporary entries. Defer the picker, exhaustive unexpected-entry detection, `x/text` until B and any `futimens` decision until C. See the [safety contract](SAFE_COPY.md) and [review status](PHASE_3_BLOCK_A_REPORT.md).

The [13 December remediation](PHASE_3_BLOCK_A_REPORT.md#engineering-and-laboratory-remediation) leaves independent ACL absence evidence, live virtual topology and effective Tuxera attribution open. A Darwin `fstatx_np` and `filesec` probe needs separate approval before implementation. Keep image execution, any recovery action, profile acceptance and the later physical Tuxera assessment separate. No mounted run is authorized.
