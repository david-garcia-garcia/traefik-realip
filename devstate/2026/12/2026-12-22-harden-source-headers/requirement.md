# Requirement
IssueKey: 2026-12-22-harden-source-headers

## Problem
A design review found ways to give a backend a forged address or header, one source header that does not work, and choices that cannot change after v1.0.0 without breaking configurations.

## Current (code)
- `plugin.go` `resolve`: an `X-Real-IP` source header gives the peer, because Traefik fills it when it is missing.
- `plugin.go` `resolve`: the first source that contains the peer wins.
- `plugin.go` `resolve`: without a valid header, the client is the peer and the request continues.
- `plugin.go` `Config`: unknown options are not detected.
- `plugin.go` `ServeHTTP`: `resetForwardedHeaders` only runs on direct traffic. Headers of other sources are not deleted: not found.
- `forwarded_headers.go` `resetForwardedHeaders`: variants with `_` only, and not those of `clientIPHeader` or `diagnosticsHeader`.
- `plugin.go` `cleanIPAddress`: `2001:db8::7:4653` is one address, and `[2001:db8::7]` is none.
- `plugin.go` `rightmostUntrusted`: skips every address in `trustedIPs`.
- `plugin.go` `parseHeaders`: `headers` cannot be empty.
- `plugin.go` `newTrustedIPs`: only CIDRs, built again for every router.

## Desired
1. `X-Real-IP` works as a source header, and the next header is read when the proxy did not send it.
2. An unknown option, at the top or in a source, is an error that names it.
3. The `X-Forwarded-*` headers of a source are reset like those of direct traffic. `keepForwardedHeaders`, in the source, lists the ones that its proxies set.
4. The headers of the sources are deleted, except the one that gave the client IP.
5. `X-Real-IP` is always the client IP, whatever `clientIPHeader` is.
6. `requireHeader`, in a source, rejects with `rejectStatusCode` the requests without a valid header.
7. The guide says when `X-Forwarded-For` is not safe and which header to use.
8. `CloudFront-Viewer-Address` is read without its port, and an address in brackets is accepted.
9. Variants of the headers that the plugin writes or deletes never reach the backend.
10. The most specific range selects the source. The same range in two sources is an error.
11. A source can have no headers. The client is then the address of the connection.
12. `trustedIPs` accepts addresses without a prefix.
13. The routers that share a configuration share its ranges.

## Affected
`plugin.go`, `forwarded_headers.go`, tests, `docker-compose.yml`, `Test-Integration.ps1`, `README.md`, `docs/client-ip.md`.

## Out of scope
- Authenticating a source with a secret header.
- Chains of a CDN and an HTTP load balancer.
- The `Forwarded` header.
- Downloading the ranges.

## Unknowns
- Whether a plugin can see the options that Traefik ignores.
- Whether a plugin keeps data between routers.
- The format of an IPv6 address in `CloudFront-Viewer-Address`: the AWS documentation only shows IPv4.

## Tensions
- 3 reverts a decision of pull request #10: the headers of a source were not cleaned.
- 3 breaks configurations that need the `X-Forwarded-Proto` of their load balancer. The plugin is in beta.
