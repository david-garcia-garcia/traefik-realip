# Requirement
IssueKey: 2026-12-22-sources-only-configuration

## Problem
The defaults let the client choose its own IP: `trustAll: true`, and an omitted `depth` reads the leftmost address. `sources` is safe, but it is one of two ways to configure the plugin. When an address looks wrong, the logs do not say why.

## Current (code)
- `plugin.go` `CreateConfig`: `trustAll: true` and four default headers with `depth: -1`.
- `plugin.go` `firstHeaderIP`: `Depth` and `RightmostUntrusted` strategies.
- `plugin.go` `ServeHTTP`: `trustedHeader` says `yes` or `no`.
- Rejecting connections from no source: not found.

## Desired
- `sources` is the only configuration. `trustAll`, `depth`, `strategy`, `clientAddress`, `forceOverwrite`, and the global `trustedIPs` and `processHeaders` disappear.
- `headerName` becomes `clientIPHeader`.
- `allowDirect` (default `true`). `false` rejects connections from no source, with `rejectStatusCode` (default 403).
- `diagnosticsHeader` replaces `trustedHeader`: key and value pairs that can grow. The access log shows why a request was rejected.
- An upgrade guide in the README.

## Affected
`plugin.go`, its tests, `docker-compose.yml`, `Test-Integration.ps1`, `README.md`, `docs/client-ip.md`, `.traefik.yml`.

## Out of scope
- Publishing a release.
- Testing ConfigMaps in a cluster.

## Unknowns
- Whether the access log sees a header written by a plugin that rejects the request.

## Tensions
- Every existing configuration breaks. The plugin is in beta and the owner asked for it.
