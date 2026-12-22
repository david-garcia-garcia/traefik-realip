# Proposal

## Why

The plugin trusts every proxy with every header. When Akamai and Cloudflare share an entrypoint, a visitor who comes through Cloudflare can send `True-Client-IP` and choose the client IP.

## What Changes

- New option `sources`. Each source has its own `trustedIPs` and `processHeaders`.
- The address of the connection selects the source, and only its headers are read. Any other connection is direct traffic.
- `sources` does not start together with `trustAll: true`, `trustedIPs` or `processHeaders`.
- The guide covers mixed traffic, ranges in ConfigMaps, and Akamai without `True-Client-IP`.
- The README is rewritten around the safe setup.

Out of scope: cleaning `X-Forwarded-*` headers, and changing the defaults.

## Capabilities

### New Capabilities

- `core_realip_client-ip_sources`: resolve the client IP according to the proxy that made the connection.

### Modified Capabilities

None.

## Impact

- `Config` gains `sources`. Existing configurations are not affected.
- With a CDN that sends its own client IP header, the entrypoint no longer needs `forwardedHeaders.trustedIPs`.
