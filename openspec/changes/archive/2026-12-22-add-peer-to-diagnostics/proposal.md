# Proposal

## Why

After `rewriteRemoteAddr`, nothing in the request says which proxy made the connection.

## What Changes

- The diagnostics header ends with `peer`, the address of the connection.
- The guide corrects the CrowdSec settings, and explains the optional rewrite and the updates of a ConfigMap.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `core_realip_client-ip_sources`: diagnostics include the address of the connection.

## Impact

- Anything that compares the whole value of the header must look for its keys instead. The option is not in any release yet.
