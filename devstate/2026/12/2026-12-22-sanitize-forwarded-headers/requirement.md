# Requirement
IssueKey: 2026-12-22-sanitize-forwarded-headers

## Problem
The plugin has one `trustedIPs` list for every header. When two CDNs share an entrypoint, a visitor who comes through one of them can send the header of the other and choose the client IP.

## Current (code)
- `plugin.go` `Config`: one `trustedIPs`, one `processHeaders`.
- `plugin.go` `extractRealIP`: reads every header in order for any trusted peer.
- `plugin.go` `rightmostUntrusted`: skips every address in `trustedIPs`.
- Binding a header to its proxies: not found.
- `docs/client-ip.md`: covers a single CDN and requires the ranges on the entrypoint.
- `README.md`: most examples use the defaults, which let the client choose its IP.

## Desired
- A `sources` list. Each source has its own `trustedIPs` and `processHeaders`.
- The connection decides the source. Only that source's headers are read.
- A connection that matches no source is direct traffic. Its own address is the client IP.
- Configurations without `sources` behave as before.
- Each list accepts a ConfigMap value.
- The guide covers mixed traffic, and Akamai without `True-Client-IP`.
- The README is easy to follow and recommends safe settings.

## Affected
`plugin.go`, its tests, `docker-compose.yml`, `Test-Integration.ps1`, `README.md`, `docs/client-ip.md`, `.traefik.yml`.

## Out of scope
- Cleaning `X-Forwarded-*` headers in the plugin.
- Changing the defaults.
- Proving that a request came through the operator's own CDN account.

## Unknowns
- Whether Traefik fills nested lists from a ConfigMap.
- Whether default `processHeaders` mix with the ones the user sets.

## Tensions
- The branch name keeps the first idea, cleaning headers. The pull request is already open on it.
