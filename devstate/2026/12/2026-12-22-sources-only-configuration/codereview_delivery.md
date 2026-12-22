# Delivery

## Motivation
With its default settings, the plugin believed any visitor: `trustAll` was `true`, and the address was read from the end of the header that the visitor writes. A request with `X-Forwarded-For: 1.1.1.1` was seen as `1.1.1.1`.

`sources` already solved this, but it was one of two ways to configure the plugin, and the unsafe one was the default.

When an address looked wrong, nothing said how it had been chosen. There was also no way to accept only the traffic of a CDN.

Priority: P2 — the default settings let visitors choose their IP; setting trusted ranges avoids it

## Implementation
`sources` is now the only configuration. Every header is read from the right, skipping the proxies of its source, so the options that chose a position are gone.

An old configuration does not start. The error names the removed options and links to an upgrade guide. It is not translated automatically, because that could pick a different address without anyone noticing.

The plugin writes how it chose each address in a diagnostics header, also when it rejects the request, because Traefik reads the headers for its access log at the end.

## What this changes
**Operators.** Breaking. Configurations must move to `sources`, and `headerName` is now `clientIPHeader`. New `allowDirect` and `rejectStatusCode` reject traffic that does not come from a known proxy. `diagnosticsHeader` replaces `trustedHeader` and explains each decision in the access log.

**Admin users.** None.

**Developers.** `HeaderConfig` and the strategies are removed from the Go package. Backends that read the old `trustedHeader` must stop, because nothing overwrites it any more.

**End users.** None.
