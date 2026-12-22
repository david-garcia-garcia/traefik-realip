# Design

## Context

`sources` already resolves the client IP safely. The older options remain beside it, with unsafe defaults.

## Goals / Non-Goals

- Goal: no configuration trusts a header by omission.
- Goal: the access log explains each address and each rejection.
- Non-goal: translate old configurations. A silent translation could pick another address.

## Decisions

- Headers of one address and lists use the same walk from the right, so sources only need header names.
- The headers are written before rejecting. The access log reads them when the request ends.
- Diagnostics are `key=value` pairs. Keys can be added, but the meaning of the existing ones cannot change.
- Source and header names are limited to letters, digits, `-` and `_`, so they cannot break that format.
- When the plugin is disabled, the rest of the configuration is not checked, so it can always be switched off.

## Risks / Trade-offs

- Traefik ignores unknown options. A custom `headerName` that is not renamed writes the IP in `X-Real-IP` instead. The upgrade guide warns about it.
- With `allowDirect: false`, outdated ranges reject real visitors, and health checks sent straight to the entrypoint are rejected.
