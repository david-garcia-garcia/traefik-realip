# Requirement
IssueKey: 2026-12-22-prefix-go-tests-zzz

## Problem
Go test files do not share a file-name prefix, so they are listed between the production files they test.

## Current (code)
- `iplookup_test.go`: test file at the repository root, no prefix.
- `plugin_test.go`: test file at the repository root, no prefix.
- `resolution_test.go`: test file at the repository root, no prefix.
- Other tracked `*_test.go` files: not found.

## Desired
Every Go test file name starts with `zzz_`.

## Affected
The three files above. File names only.

## Out of scope
- Renaming test functions or changing test contents.
- `Test-Integration.ps1`, which is not a Go test file.
- Enforcing the prefix in CI.

## Unknowns
- Whether the Go toolchain, CI or docs depend on the current names.

## Tensions
none.
