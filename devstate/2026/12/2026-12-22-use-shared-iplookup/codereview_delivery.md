# Delivery

## Motivation
The plugin checks every connecting address against `trustedIPs` to decide whether it may believe the client IP headers. It used its own CIDR lookup for that check.

The same lookup is published and tested in `traefik-middleware-utilities`. With two copies, a fix made in one does not reach the other. This repository already had to fix its copy once, when trusting `2a02:26f0::/32` also trusted `42.2.38.240`.

Priority: P3 — internal duplication, with no current user or operator harm

## Implementation
`New` fills an `iplookup.Helper` from the library (v1.0.15), and `isTrustedIP` asks it whether an address is covered. The local lookup is removed. The library is committed in `vendor/`, because Traefik loads plugin dependencies from there.

The old and new lookups gave the same answer on 1,000,000 random addresses. Tests now check the trust rules through the plugin.

## What this changes
**Operators.** None.

**Admin users.** None.

**Developers.** The lookup now comes from `traefik-middleware-utilities`. To update it, raise the version in `go.mod` and run `go mod vendor`. The exported `IpLookupHelper` type and its constructors are gone.

**End users.** None.
