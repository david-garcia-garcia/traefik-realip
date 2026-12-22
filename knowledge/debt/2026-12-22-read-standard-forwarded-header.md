# Read the standard Forwarded header

IssueKey: 2026-12-22-harden-source-headers
Size: large
Action: note

## Why this follow-up
Proxies that only send the Forwarded header of RFC 7239 cannot be used.

## Why it was not taken
It has its own format, and none of the proxies in the guide needs it.

## Risks
A source with Forwarded finds no valid address, and says so in the diagnostics header.
