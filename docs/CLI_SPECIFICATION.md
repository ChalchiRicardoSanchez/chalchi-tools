# CLI specification (proposed)
```
chalchi --help
chalchi version
chalchi copy --dest /path/dest /path/source1 /path/source2
chalchi copy --delay 250ms --retries 3 --dest /path/dest /path/source
chalchi copy --delay 0 --dest /path/dest /path/source
chalchi copy --verify-only --dest /path/dest /path/source
chalchi copy --dry-run --dest /path/dest /path/source
chalchi dev scan --path .
chalchi dev clean dotnet --path . --dry-run
chalchi dev clean dotnet --path . --apply
chalchi dev clean dotnet --path . --apply --yes
chalchi network ip --local
chalchi network ip --public
chalchi cleanup --dry-run
chalchi system info
```
Cleanup defaults to preview; --apply is required for writes and --yes only bypasses confirmation, not validation. Copy requires confirmation unless explicit --yes, never overwrites different files. --verify-only and --dry-run do not write to target; reject incompatible options. Exit 0 success, 1 operational failure/conflict, 2 invalid usage, 130 interruption. Bare chalchi opens interactive menu when TUI exists; otherwise help. Noninteractive invocations never hang waiting for input. These are planned interfaces, not existing commands.

Additional proposed commands (not implemented):
```
chalchi network ip --all
chalchi network ip --interface en0
chalchi network interfaces
chalchi cleanup xcode --dry-run
chalchi cleanup android --dry-run
chalchi cleanup docker --dry-run
chalchi cleanup history
chalchi cleanup report
```
--all explicitly includes public lookup; --interface is local-only. Cleanup --dry-run cannot be disabled interactively. Report export is an explicit local write; strict preview does not create persistent state. Docker volume removal requires separate typed confirmation, even with --yes. Define detailed subcommand flags during the corresponding phase.

## Mobile project cleanup (planned)
```
chalchi dev clean flutter --path .
chalchi dev clean react-native --path . --dry-run
chalchi dev clean android --path . --apply
chalchi dev clean ios --path . --apply
chalchi dev clean mobile --path . --dry-run
chalchi dev clean flutter --path . --artifacts-only --variant debug --apply
chalchi dev clean react-native --path . --include-release --apply
```
`--artifacts-only` restricts candidates to validated packaged outputs; `--variant debug` excludes release and unknown. `--include-release` expands the plan but requires separate explicit confirmation for release/unknown archives; `--yes` cannot bypass it. Unknown output locations are report-only unless separately validated. Preview never invokes build/clean tools or writes persistent state. Reject incompatible flags. See MOBILE_CLEANUP.md.
