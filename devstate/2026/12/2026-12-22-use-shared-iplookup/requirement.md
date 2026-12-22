# Requirement
IssueKey: 2026-12-22-use-shared-iplookup

## Problem
The plugin keeps its own CIDR lookup. The same lookup is already published and tested in `traefik-middleware-utilities`, so fixes must be made twice.

## Current (code)
- `iplookup.go`: `IpLookupHelper`, a binary tree per IP family.
- `plugin.go` `New`: builds the helper from `trustedIPs`.
- `plugin.go` `isTrustedIP`: the only production lookup call.
- `zzz_iplookup_test.go`, `zzz_resolution_test.go`: tests that call the helper directly.
- Third-party dependencies in `go.mod`: not found.

## Desired
The plugin uses package `iplookup` of `github.com/david-garcia-garcia/traefik-middleware-utilities`, and the custom lookup is removed.

## Affected
`iplookup.go`, `plugin.go`, the tests above, `go.mod`, `go.sum`, `vendor/`.

## Out of scope
- Changing which `trustedIPs` entries are accepted, including bare addresses.
- Adopting other packages of the library.

## Unknowns
- Whether both lookups give the same answers.
- Whether the package loads in Yaegi, the interpreter Traefik runs plugins with.

## Tensions
none.
