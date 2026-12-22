# Design

## Context

Only direct traffic was cleaned. The headers of a source were left alone because some setups need them.

## Goals / Non-Goals

- Goal: a backend cannot receive an address or a forwarded header that the visitor chose, unless the operator asked to keep it.
- Goal: choices that would break configurations are closed before v1.0.0.
- Non-goal: prove that a request came through the operator's own CDN account.
- Non-goal: chains of a CDN and an HTTP load balancer, the `Forwarded` header, and downloading ranges.

## Decisions

- Direct traffic and sources share one cleaning. A source without `keepForwardedHeaders` leaves the same headers as direct traffic.
- `X-Forwarded-For` becomes the client IP when `RemoteAddr` is still the proxy, and is deleted otherwise, because Traefik adds `RemoteAddr` to it.
- `X-Forwarded-Port` follows the `X-Forwarded-Proto` that is kept, as in Traefik.
- `X-Real-IP` with the address of the connection counts as missing: Traefik writes that value when the header is not there.
- Unknown options are collected with the `remain` tag of `mapstructure`, which Traefik uses to decode them.
- The prepared sources are kept in the package by the text of their configuration. The store is emptied when it reaches its limit, so old lists do not pile up.
- `requireHeader` is `false` by default, because the health checks of a load balancer have no header.

## Risks / Trade-offs

- A load balancer that ends TLS needs `keepForwardedHeaders: [X-Forwarded-Proto]`, or the backend sees `http`.
- An egress address inside the ranges of the CDN is still skipped in `X-Forwarded-For`. The guide recommends the header of the CDN.
