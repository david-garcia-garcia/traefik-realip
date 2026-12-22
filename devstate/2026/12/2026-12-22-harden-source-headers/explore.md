# Explore
## Concepts
- `Plugin.resolve` (`plugin.go`): chooses the source and the client IP.
- `Plugin.ServeHTTP` (`plugin.go`): writes the result. The only caller of `resolve` and of `resetForwardedHeaders`.
- `resetForwardedHeaders` (`forwarded_headers.go`): one production caller, for direct traffic.
- `iplookup.Helper` (vendored): `Contains` already returns the length of the longest prefix, and `AddEntry` accepts addresses without a prefix.
- Reproduce: a throwaway Traefik v3.8.3 with one entrypoint for each fault. Faults 1 to 6, 8 and 9 were reproduced. For 7, only the behavior of the plugin was: Cloudflare does not document what a Worker leaves in `X-Forwarded-For`.
- Outside facts used:
  - Traefik v3.8.3 `forwarded_header.go`: fills `X-Real-Ip` with the peer when it is empty, and calculates the port from `X-Forwarded-Proto`.
  - Traefik v3.8.3 `middlewareyaegi.go`: decodes the options with `mapstructure`, without `ErrorUnused`. All the routers of a middleware get the same configuration.
  - A field with the tag `mapstructure:",remain"` receives the options that match no field. Checked in Traefik, at the top and in a source.
  - Cloudflare documentation: `CF-Connecting-IP` is `2a06:98c0:3600::103` for a Worker of another zone, and that address is in its published ranges.

## Decisions
- Chosen: one cleaning for direct traffic and sources. The only difference is `keepForwardedHeaders`.
- Chosen: `X-Forwarded-For` is replaced too. Without `rewriteRemoteAddr` it gets the client IP, so that Traefik produces `client, proxy`.
- Chosen: an `X-Real-IP` equal to the peer counts as missing. The client IP is the same when no other header is left.
- Chosen: compare prefix lengths instead of a new lookup shared by all the sources.
- Chosen: keep the prepared sources in the package, by the text of their configuration, with a limit.
- Chosen: `CloudFront-Viewer-Address` is known by its name. `2001:db8::7:4653` cannot be told apart from an address in other headers.
- Rejected: an option with the format of each header. Only one known header needs it.
- Rejected: `requireHeader: true` by default. The health checks of a load balancer have no header.
- Live contract: the headers that a backend receives, and which configurations start.

## Open questions
- Q: Are the forwarded headers of a source deleted by default?
  Rank: bounded asked — `resetForwardedHeaders` has 1 call site, in `plugin.go`, searched in the whole repository; Desired 3 names it
  Decision: resolved — yes, with `keepForwardedHeaders`. The review recommended it and the owner asked to fix all its findings.
  By: explore
- Q: Who owns the client address?
  Rank: additive asked — no new calculation; Desired 1 names the header
  Decision: resolved — the connection, for the peer, and the header of its source, for the client. The plugin is that owner for everything after it.
  By: explore
- Q: Is a public egress inside the ranges of a CDN skipped in `X-Forwarded-For`?
  Rank: additive asked — documentation only; Desired 7 names it
  Decision: assumed — yes, still. The plugin cannot tell it apart from a proxy. The guide says to use the header of the CDN.
  By: explore
- Q: What does `CloudFront-Viewer-Address` contain for an IPv6 visitor?
  Rank: additive asked — new branch for one header name; Desired 8 names it
  Decision: assumed — the address and the port, with or without brackets. Both are read.
  By: explore
