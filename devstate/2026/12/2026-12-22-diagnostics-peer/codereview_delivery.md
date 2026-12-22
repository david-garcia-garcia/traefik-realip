# Delivery

## Motivation
With `rewriteRemoteAddr`, the address of the connection becomes the client. After that, nothing in the request says which proxy it came through. Only the access log of Traefik keeps it.

The guide also said that the CrowdSec bouncer may need no settings. Its current version reads `X-Forwarded-For` by default, where a visitor can write.

Priority: P3 — the proxy address is lost after the rewrite; the access log still has it

## Implementation
The diagnostics header now ends with `peer`, the address of the connection. It is written on every request, so the format does not depend on the settings.

## What this changes
**Operators.** The diagnostics header has a new key, for example `source=akamai, ip=True-Client-IP, peer=198.51.100.20`. The CrowdSec bouncer needs `ForwardedHeadersCustomName`. The guide also explains when `rewriteRemoteAddr` is needed, and how Traefik applies a ConfigMap change.

**Admin users.** None.

**Developers.** Backends can read the address of the proxy from that header.

**End users.** None.
