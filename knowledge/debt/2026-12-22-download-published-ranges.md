# Download the ranges that a CDN publishes

IssueKey: 2026-12-22-harden-source-headers
Size: large
Action: note

## Why this follow-up
The ranges change, and operators need a scheduled job to update them.

## Why it was not taken
A plugin needs to download, check and keep the last valid list, and to stop when Traefik discards it.

## Risks
Outdated ranges reject visitors or give the address of the CDN.
