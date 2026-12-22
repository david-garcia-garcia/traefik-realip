# Support a CDN behind an HTTP load balancer

IssueKey: 2026-12-22-harden-source-headers
Size: large
Action: note

## Why this follow-up
Every connection comes from the load balancer, so the sources of the CDNs cannot be told apart.

## Why it was not taken
It needs a design: the address resolved by one source would select the next one, and a visitor with an address of a CDN must not be able to use it.

## Risks
Those setups can only read X-Forwarded-For, with the ranges of the load balancer and of the CDNs in one source.
