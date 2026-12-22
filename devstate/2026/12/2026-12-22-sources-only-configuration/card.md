## Motivation
With its default settings, the plugin believed any visitor: `trustAll` was `true`, and the address was read from the end of the header that the visitor writes. A request with `X-Forwarded-For: 1.1.1.1` was seen as `1.1.1.1`.

`sources` already solved this, but it was one of two ways to configure the plugin, and the unsafe one was the default.

When an address looked wrong, nothing said how it had been chosen. There was also no way to accept only the traffic of a CDN.

Priority: P2 — the default settings let visitors choose their IP; setting trusted ranges avoids it

## Implementation
`sources` is now the only configuration. Every header is read from the right, skipping the proxies of its source, so the options that chose a position are gone.

An old configuration does not start. The error names the removed options and links to an upgrade guide. It is not translated automatically, because that could pick a different address without anyone noticing.

The plugin writes how it chose each address in a diagnostics header, also when it rejects the request, because Traefik reads the headers for its access log at the end.

## What this changes
**Operators.** Breaking. Configurations must move to `sources`, and `headerName` is now `clientIPHeader`. New `allowDirect` and `rejectStatusCode` reject traffic that does not come from a known proxy. `diagnosticsHeader` replaces `trustedHeader` and explains each decision in the access log.

**Admin users.** None.

**Developers.** `HeaderConfig` and the strategies are removed from the Go package. Backends that read the old `trustedHeader` must stop, because nothing overwrites it any more.

**End users.** None.

## Merge readiness
Ready for review. 0 items remain.

Priority: P2 — the default settings let visitors choose their IP; setting trusted ranges avoids it
Reviewed head: 5627936
Owner decision: None.

## Review scores
| Measure | Result | What it means |
| --- | --- | --- |
| Overall readiness | 6/6 | Ready |
| CI proof | 6/6 | succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51039163230 |
| Local tests proof | N/A | remote PR — CI proof covers this |
| Review resolution | 6/6 | no open PR comments |

## Verification
| Check | Result | Evidence |
| --- | --- | --- |
| Branch | 2026-12-22-sources-only-configuration pushed | `git` |
| OpenSpec | configure-only-by-source | `openspec/` |
| Pull request | https://github.com/david-garcia-garcia/traefik-realip/pull/9 | pr-host |
| CI | build 51039163230 succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51039163230 | https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51039163230 |
| Local tests | passed | handoff.yaml localTests |
| PR comments | no comments | devstate/comments.md |

## Specs
Worktree:
- [core_realip_client-ip_sources](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sources-only-configuration/openspec/changes/archive/2026-12-22-configure-only-by-source/proposal.md) — modified

Completed:
- [core_realip_client-ip_sources](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sources-only-configuration/openspec/specs/core_realip_client-ip_sources/spec.md) — modified


## Deviations from the ask
None.

## Follow-up issues
None.

## How this fits together
Ticket 2026-12-22-sources-only-configuration on branch 2026-12-22-sources-only-configuration targeting master; PR https://github.com/david-garcia-garcia/traefik-realip/pull/9; CI build 51039163230 succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51039163230.

## Explore Decisions
None.

## Findings
None.

## Axis review
[Standards](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sources-only-configuration/devstate/2026/12/2026-12-22-sources-only-configuration/codereview_standards.md) — 0 total, 0 pending, 0 completed
[Nitpicks](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sources-only-configuration/devstate/2026/12/2026-12-22-sources-only-configuration/codereview_nitpicks.md) — 1 total, 0 pending, 0 completed, 1 skipped
[Spec](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sources-only-configuration/devstate/2026/12/2026-12-22-sources-only-configuration/codereview_spec.md) — 2 total, 0 pending, 2 completed
[Scope](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sources-only-configuration/devstate/2026/12/2026-12-22-sources-only-configuration/codereview_scope.md) — 0 total, 0 pending, 0 completed
[Security](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sources-only-configuration/devstate/2026/12/2026-12-22-sources-only-configuration/codereview_security.md) — 3 total, 0 pending, 3 completed
[Performance](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sources-only-configuration/devstate/2026/12/2026-12-22-sources-only-configuration/codereview_performance.md) — 0 total, 0 pending, 0 completed
[Dead](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sources-only-configuration/devstate/2026/12/2026-12-22-sources-only-configuration/codereview_dead.md) — 0 total, 0 pending, 0 completed
[Test coverage](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sources-only-configuration/devstate/2026/12/2026-12-22-sources-only-configuration/codereview_coverage.md) — 2 total, 0 pending, 2 completed


## Agent review details

### Review metrics
| Metric | Value | Why it matters |
| --- | --- | --- |
| Specs in this PR | 0 added / 2 modified | Same list as ## Specs |
| Open reviewer comments walked | 0 FIX / 0 ANSWER / 0 open | Unanswered review is merge risk |
| Reviewed head | 56279361c226c71adab32e04f6fbc459ca994370 | Card must match the branch you measured |

### Stored data model
None.
