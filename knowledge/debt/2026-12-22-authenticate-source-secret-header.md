# Authenticate a source with a secret header

IssueKey: 2026-12-22-harden-source-headers
Size: large
Action: note

## Why this follow-up
The ranges of a CDN are shared by all its customers, so another customer can send a chosen address.

## Why it was not taken
It is a new option that can be added without breaking configurations. The secret must also be kept out of the backend and the access log.

## Risks
Until then, operators need mTLS on the entrypoint or a router rule on a secret header.
