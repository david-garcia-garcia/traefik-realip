# Proposal

## Why

Proxies that only send `X-Forwarded-For` need their ranges in the plugin and in the static configuration of Traefik. `insecure: true` avoids the second list, but it lets direct visitors forge the other `X-Forwarded-*` headers.

## What Changes

- On direct traffic, the plugin deletes the forwarded headers that Traefik manages, and calculates the basic ones from the connection.
- The guide uses `insecure: true` for proxies that only send `X-Forwarded-For`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `core_realip_client-ip_sources`: direct traffic cannot forge forwarded headers.

## Impact

- The ranges are only in the plugin, and change without a restart.
- A proxy that is trusted by the entrypoint but is in no source loses its `X-Forwarded-*` headers.
