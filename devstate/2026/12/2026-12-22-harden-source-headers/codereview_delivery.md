# Delivery

## Motivation
A design review ran the plugin in Traefik v3.8.3 and looked for ways to give a backend a forged address, and for choices that could not change after v1.0.0.

The client IP that the plugin publishes could not be forged by a direct visitor. What surrounded it could:

- With `forwardedHeaders.insecure`, a visitor who came through a CDN could send `X-Forwarded-Host` or `X-Forwarded-Tls-Client-Cert`, and the backend received it.
- A direct visitor could send `True-Client-IP: 1.1.1.1`. The plugin ignored it, but the backend received it.
- `allowdirects: false`, a misspelled option, was ignored, and the entrypoint kept accepting direct traffic.
- `X-Real-IP` did not work as a source header. Traefik fills it with the address of the proxy when it is missing, so the proxy became the client and the next header was never read.

Priority: P2 — backends that read those headers can be deceived; a load balancer that sends only one header gives a wrong client

## Implementation
Direct traffic and sources now go through one cleaning. It deletes the forwarded headers and the headers of all the sources, and calculates the basic ones from the connection. Each source lists in `keepForwardedHeaders` the ones that its proxies always overwrite.

An `X-Real-IP` with the address of the connection counts as missing. Unknown options reach the plugin through a field that `mapstructure` fills with whatever matches nothing, and are an error.

The source with the most specific range is selected. The routers that share a configuration share its ranges: with 300 routers and 600 ranges, Traefik answered after 0.4 s instead of 5.4 s, in one local measurement of each.

An address in the ranges of a CDN is still skipped in `X-Forwarded-For`, although it can belong to a visitor, such as a Cloudflare Worker. The guide recommends the header of the CDN.

## What this changes
**Operators.** Breaking. If TLS ends in the load balancer, its source needs `keepForwardedHeaders: [X-Forwarded-Proto]`. Unknown options and repeated ranges stop the routers that use them. With `rewriteRemoteAddr`, remove `ipStrategy.depth` and `excludedIPs` from other middlewares. New options: `requireHeader`, sources without `headers`, and addresses without a prefix.

**Admin users.** None.

**Developers.** None.

**End users.** None.
