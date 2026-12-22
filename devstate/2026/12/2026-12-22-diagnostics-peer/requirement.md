# Requirement
IssueKey: 2026-12-22-diagnostics-peer

## Problem
With `rewriteRemoteAddr`, the middlewares and the backend cannot know which proxy made the connection. The guide also says that the CrowdSec bouncer may need no settings, which is not true for its current version.

## Current (code)
- `plugin.go` `diagnostics`: source, origin of the IP, reason and action.
- `docs/client-ip.md`: CrowdSec row, and nothing about how a ConfigMap change is applied.

## Desired
- The diagnostics header always ends with `peer=<address of the connection>`.
- The guide gives the CrowdSec settings, says that `rewriteRemoteAddr` is optional, and explains how Traefik applies a ConfigMap change.

## Affected
`plugin.go`, tests, `Test-Integration.ps1`, `README.md`, `docs/client-ip.md`.

## Out of scope
- Testing ConfigMaps in a cluster.

## Unknowns
None.

## Tensions
None.
