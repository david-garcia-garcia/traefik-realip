# Explore
## Concepts
- `decision.diagnostics` (`plugin.go`): builds the header. Keys can be added.
- Outside facts used:
  - CrowdSec bouncer `GetRemoteIP`: with an empty list of trusted IPs it reads the header, `X-Forwarded-For` by default, from any connection.
  - Traefik v3.8.3: the CRD provider watches ConfigMaps, skips a configuration that did not change, and otherwise builds every router and middleware again.

## Decisions
- Chosen: `peer` is always present, also without `rewriteRemoteAddr`, so the format does not depend on the settings.
- Rejected: a separate option and header. The diagnostics header was designed to grow.
- Live contract: the keys of the diagnostics header.

## Open questions
None.
