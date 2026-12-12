# Mobile Development Cleanup (Phase 6)

## Scope
Project-local generated artifacts only. System-wide Xcode DerivedData, Android SDK, Gradle user caches and simulators remain in System Cleanup. Initial support is macOS; other platforms require tests.

| Ecosystem | Detection | Candidate locations (not unconditional deletion) |
|---|---|---|
| Flutter | pubspec.yaml with Flutter SDK dependency | build/, .dart_tool/, android/app/build/, ios/build/ when generated and validated |
| React Native | package.json with react-native dependency | android/app/build/, android/build/, android/.gradle/, ios/build/ when validated |
| Android | Gradle settings/build files and Android plugin/module evidence | module build/, project .gradle/, known outputs/apk and outputs/bundle |
| iOS/Swift | .xcodeproj/.xcworkspace or Package.swift with matching context | project-local build/, .build/ when validated; archives report-only by default |

APK, AAB and IPA files are inventoried inside validated generated locations only. Do not delete all matching extensions recursively. Debug/release/flavor/unknown classification uses project metadata and known output conventions; names alone are insufficient. Custom paths are report-only until validated. Preserve release and unknown archives by default, including when nested in a candidate build directory. Split the plan into safe children or skip the entire parent. Preserve source, assets, pubspec/package files, lockfiles, Gradle/Xcode settings, keystores, certificates, provisioning profiles, Pods and node_modules. No dependency removal in initial mobile scope.

## Workflow
Detect projects; inspect generated paths and classify artifacts; deduplicate nested candidates; show path, owner, variant, protection and estimated bytes; confirm explicit apply; revalidate plan, project scope, filesystem identity and active-build state; remove only approved safe paths; report removed/skipped/failed and estimated versus observed space. Refuse ambiguous active-build state. Preview must not mutate filesystem or invoke build tools. No automatic sudo. Do not run flutter clean, gradle clean or xcodebuild clean blindly; direct scoped removal is preferred for selective plans. No deletion of external distribution copies.

## CLI examples
- chalchi dev clean flutter --path . --dry-run
- chalchi dev clean react-native --path . --apply
- chalchi dev clean mobile --path . --dry-run
- chalchi dev clean android --path . --artifacts-only --variant debug --apply
- chalchi dev clean ios --path . --include-release --apply

Default preview. --apply and confirmation required. --include-release requires separate explicit confirmation, not bypassed by --yes; unknown archives require separate identification and consent. --artifacts-only never removes parent build directories. Variant filtering cannot remove other variants via parent deletion. No implicit build or reinstall after cleanup.

## Release gates
See MOB-01 through MOB-06 in stories.md and mobile fixtures in TESTING_STRATEGY.md. Validate on disposable real Flutter and React Native projects, including mixed debug/release outputs, before claiming support. This document is a proposed specification, not implemented functionality.
