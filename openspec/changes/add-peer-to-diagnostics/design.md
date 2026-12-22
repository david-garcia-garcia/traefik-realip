# Design

## Context

The diagnostics header has `key=value` pairs, and keys can be added.

## Goals / Non-Goals

- Goal: keep the address of the proxy after the rewrite.
- Non-goal: identify the CDN account that the request came through.

## Decisions

- Write `peer` on every request, so the format does not depend on the settings.
- It comes from the connection, so it is not text sent by the client.

## Risks / Trade-offs

- The backend receives the address of the proxy. `diagnosticsHeader: ""` avoids it.
