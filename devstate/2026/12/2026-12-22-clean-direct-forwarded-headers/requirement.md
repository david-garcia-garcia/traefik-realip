# Requirement
IssueKey: 2026-12-22-clean-direct-forwarded-headers

## Problem
A proxy that only sends `X-Forwarded-For` needs its ranges twice: in the plugin, and in the static `forwardedHeaders.trustedIPs`, which needs a restart. `insecure: true` avoids the second list, but direct visitors can then forge `X-Forwarded-Proto`, `X-Forwarded-Host` and others.

## Current (code)
- `plugin.go` `ServeHTTP`: writes the client IP and diagnostics headers. It does not touch `X-Forwarded-*`.
- `docs/client-ip.md`: asks not to use `insecure: true`.

## Desired
- On a connection that matches no source, the plugin deletes the `X-Forwarded-*` headers that Traefik manages, and calculates `Proto`, `Host` and `Port` from the connection.
- There is no option to disable it.
- The guide recommends `insecure: true` where `X-Forwarded-For` is needed.

## Affected
`plugin.go`, `forwarded_headers.go`, tests, `docker-compose.yml`, `Test-Integration.ps1`, `README.md`, `docs/client-ip.md`.

## Out of scope
- Cleaning the headers that arrive from a source.
- Updating the ranges automatically.

## Unknowns
None.

## Tensions
- Router rules, traces and requests without a router read the headers before the plugin. The owner accepts it.
