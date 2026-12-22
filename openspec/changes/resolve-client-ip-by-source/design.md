# Design

## Context

`extractRealIP` reads the configured headers in order when the connection comes from `trustedIPs`. That is one list, whatever the header.

## Goals / Non-Goals

- Goal: a header is only believed when it comes from the proxies allowed to send it.
- Goal: no change for configurations without `sources`.
- Non-goal: tell apart two customers of the same CDN. They share its addresses.

## Decisions

- Select the source once, from the address of the connection. Chained instances would compare the second list with the resolved client.
- The first matching source wins when ranges overlap.
- `RightmostUntrusted` skips only the ranges of the selected source. A visitor with an address of another CDN is a visitor.
- The address of the connection is always the fallback, and a value that is not an IP address leads to that fallback.
- Fail at startup when `sources` is mixed with the options it replaces.

## Risks / Trade-offs

- One invalid list stops every router that uses the middleware. This already happens with `trustedIPs`.
- Inside `sources`, `depth` defaults to `0` (rightmost), because sources have no default entries to inherit `-1` from. It is the safer value.
