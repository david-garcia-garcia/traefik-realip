# Delivery

## Motivation
The plugin's Go tests live in the same root folder as its production files. In an alphabetical listing, `iplookup_test.go`, `plugin_test.go` and `resolution_test.go` appear mixed with the files they test.

This makes the production files harder to pick out. The repository also had no OpenSpec structure or workflow settings for later changes.

Priority: P3 — tests and internal clarity, with no current user or operator harm

## Implementation
The three Go test files are renamed with a `zzz_` prefix and their contents are unchanged. Go finds tests by the `_test.go` suffix, so the same 15 tests still run. The change also adds the initial `openspec/` structure and `knowledge/opendev.json`.

## What this changes
**Operators.** None.
**Admin users.** None.
**Developers.** Go test files are now named `zzz_*_test.go`. Name new test files the same way, because nothing checks the prefix automatically.
**End users.** None.
