# Requirement
IssueKey: 2026-12-22-sanitize-forwarded-headers

## Problem
The trusted proxy ranges are configured twice: in the entrypoint (`forwardedHeaders.trustedIPs`, static, needs a restart) and in this plugin (`trustedIPs`, dynamic). Setting the entrypoint to `forwardedHeaders.insecure: true` would leave one list, but then nothing removes the `X-Forwarded-*` headers that an untrusted client writes.

## Current (code)
- `plugin.go` `ServeHTTP`: writes `headerName`, `trustedHeader` and `req.RemoteAddr`. Reads no other forwarded header for trust.
- `plugin.go` `isRequestTrusted`: knows whether the peer is a trusted proxy.
- Removal of `X-Forwarded-*` headers in this repository: not found.
- `docs/client-ip.md` "Recommended setup": tells the reader not to use `insecure: true`, for this reason.
- `docker-compose.yml`, `Test-Integration.ps1`: entrypoints `edge` and `direct`. Neither uses `insecure: true`.

## Desired
- An option, off by default, makes the plugin do what the entrypoint does with `trustedIPs`.
- Untrusted peer: the forwarded headers Traefik manages are removed, and proto, host and port are recalculated from the connection.
- Trusted peer: those headers are kept.
- Both: `X-Forwarded-For` is removed after the client IP is resolved.
- The option refuses to start with `trustAll: true` or without `rewriteRemoteAddr`.
- The guide explains the setup with one list.

## Affected
`plugin.go`, its tests, `docker-compose.yml`, `Test-Integration.ps1`, `README.md`, `docs/client-ip.md`.

## Out of scope
- Changing the behavior of existing configurations.
- The RFC 7239 `Forwarded` header, which Traefik does not manage either.
- Requests that match no router: no middleware runs for them.

## Unknowns
- Which headers Traefik manages, and how it recalculates them.
- Whether a header Traefik fills itself can be told apart from one the client wrote.

## Tensions
- `docs/client-ip.md` advises against `insecure: true`. That advice has to become conditional on the new option.
