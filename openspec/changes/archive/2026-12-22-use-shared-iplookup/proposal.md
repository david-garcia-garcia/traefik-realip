# Proposal

## Why

The plugin has its own CIDR lookup, and the same code is published and tested in `traefik-middleware-utilities`. With one copy, a fix to the lookup is made once.

## What Changes

- `plugin.go` uses `iplookup.Helper` from `github.com/david-garcia-garcia/traefik-middleware-utilities` v1.0.15.
- Remove `iplookup.go` and its tests. The library tests the lookup itself.
- Test the trusted IP rules through the plugin.
- Commit the dependency in `vendor/`, where Traefik loads it from.

Out of scope: which `trustedIPs` entries are accepted, and other packages of the library.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The same addresses are trusted before and after, so this change sets `skip_specs: true`.

## Impact

- First third-party dependency: `go.mod`, `go.sum` and `vendor/`.
- Exported names `IpLookupHelper`, `NewIpLookupHelper` and `NewEmptyIpLookupHelper` are removed.
- The error text for an invalid CIDR changes. The entry is still rejected at startup.
