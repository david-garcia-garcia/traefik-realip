# Proposal

## Why

A visitor who comes through a source can still forge headers that the backend reads, a misspelled option leaves the entrypoint open, and `X-Real-IP` does not work as a source header. Fixing it after v1.0.0 would break configurations.

## What Changes

- **BREAKING**: the `X-Forwarded-*` headers of a source are reset, except the ones in its `keepForwardedHeaders`.
- **BREAKING**: unknown options are an error.
- **BREAKING**: the most specific range selects the source, and the same range in two sources is an error.
- The headers of the sources are deleted, except the one that gave the client IP. So are the variants of every header that the plugin writes or deletes.
- `X-Real-IP` works as a source header, and always carries the client IP to the backend.
- `requireHeader` rejects the requests of a source without a valid header.
- A source can have no headers. `trustedIPs` accepts addresses without a prefix.
- `CloudFront-Viewer-Address` and addresses in brackets are read correctly.
- Routers that share a configuration share its ranges.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `core_realip_client-ip_sources`: what the backend receives from a source, how a source is selected, and which configurations start.

## Impact

- Configurations whose backend needs `X-Forwarded-Proto` or another forwarded header from a load balancer must list it in `keepForwardedHeaders`.
- Configurations with misspelled or old options stop working until they are corrected.
