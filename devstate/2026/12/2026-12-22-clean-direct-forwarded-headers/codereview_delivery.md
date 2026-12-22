# Delivery

## Motivation
Some proxies only send the client IP in `X-Forwarded-For`. Traefik deletes that header unless the entrypoint trusts the proxy, so its ranges were needed twice: in the plugin, and in the static configuration, where a change needs a restart.

`forwardedHeaders.insecure: true` avoids the second list, but it lets everything through. A visitor who connected directly could send `X-Forwarded-Proto: https` or a false client certificate, and the backend received them.

Priority: P3 — ranges must be kept in two places; the second list still works

## Implementation
When a connection matches no source, the plugin does what Traefik does on an entrypoint that trusts nobody. It deletes the same headers, and calculates the protocol, host and port from the connection.

An integration test sends the same forged request to an entrypoint with `insecure` and to one without it, and compares what the backend receives.

Router rules, traces and requests without a router still see the forged headers, because they run before the plugin. The guide explains it.

## What this changes
**Operators.** Proxies that only send `X-Forwarded-For` can use `insecure: true`, and their ranges stay only in the plugin. The plugin must be the first middleware of the entrypoint. Proxies that send `X-Forwarded-*` must be in a source, or those headers are lost.

**Admin users.** None.

**Developers.** None.

**End users.** None.
