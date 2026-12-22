# Delivery

## Motivation
One entrypoint can receive visitors through Akamai, through Cloudflare, and directly. Akamai sends the client IP in `True-Client-IP`, and Cloudflare in `CF-Connecting-IP`.

The plugin had one list of trusted ranges for every header. A visitor who came through Cloudflare could send `True-Client-IP: 1.1.1.1`, and the plugin took `1.1.1.1` as the client. Using one instance per CDN had the same problem when the visitor's own address belonged to the other CDN.

Rate limits, IP allow lists and geoblocking use that address, so a visitor could get past them.

Priority: P2 — visitors can choose their IP when two CDNs share an entrypoint; separate entrypoints avoid it

## Implementation
The new `sources` option gives each CDN its own ranges and headers. The plugin finds the source that contains the address of the connection and reads only its headers. Any other connection is direct traffic, and its own address is the client.

The choice is made once, before `RemoteAddr` is rewritten. `sources` does not start together with the options it replaces, so a leftover setting is reported instead of ignored.

## What this changes
**Operators.** New optional setting `sources`. Each list of ranges can come from its own Kubernetes ConfigMap, and a CDN with its own header no longer needs `forwardedHeaders.trustedIPs` on the entrypoint.

**Admin users.** None.

**Developers.** `Config` gains `Sources`. Configurations without it gave the same results as before in 400,000 random comparisons.

**End users.** None.
