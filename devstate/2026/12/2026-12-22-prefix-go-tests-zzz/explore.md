# Explore
## Concepts
- Go test files: `iplookup_test.go`, `plugin_test.go`, `resolution_test.go`, all in the root package. Each one holds unit tests; no production code imports them.
- Connection: `go test ./...` in `.github/workflows/ci.yml` and `Makefile` finds test files by the `_test.go` suffix, so a prefix does not affect discovery.
- Call sites: 0 references to the three file names. Searched every tracked file except `devstate/`.
- Reproduce: listed tracked `*_test.go` files. 3 found, 0 with the prefix. `go test ./...` passes with 15 tests before the change.
- Outside facts used: none beyond the Go suffix rule, which the local test run checks.

## Decisions
- Chosen: rename the three files with `git mv` and leave their contents unchanged, so history follows the files.
- Rejected: `_zzz` or `.zzz` style prefixes. Go ignores files that start with `_` or `.`.
- Rejected: a CI check for the prefix. The ask does not include it.
- no live contract

## Open questions
- Q: Does "every Go test" mean the file names or also the test function names?
  Rank: additive asked — file names only, no callers; `requirement.md` Desired names the file name
  Decision: resolved — file names only. The ask says the prefix goes in the file.
  By: explore
