# Proposal

## Why

The defaults let the client choose its own IP. The plugin has two ways to be configured, and only `sources` is safe by design. When an address looks wrong, nothing says how it was chosen.

## What Changes

- **BREAKING**: `sources` is required. `trustAll`, `trustedIPs`, `processHeaders`, `depth`, `strategy`, `clientAddress` and `forceOverwrite` are removed.
- **BREAKING**: `headerName` is renamed to `clientIPHeader`.
- **BREAKING**: `trustedHeader` is replaced by `diagnosticsHeader`.
- New options `allowDirect` and `rejectStatusCode`, to reject connections that match no source.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `core_realip_client-ip_sources`: sources are mandatory, direct traffic can be rejected, and each decision is explained.

## Impact

- Existing configurations do not start until they are migrated. The error links to the upgrade guide.
- A chain of proxies with unknown addresses is no longer supported. Their ranges must be listed.
