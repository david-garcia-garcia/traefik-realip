## Motivation
One entrypoint can receive visitors through Akamai, through Cloudflare, and directly. Akamai sends the client IP in `True-Client-IP`, and Cloudflare in `CF-Connecting-IP`.

The plugin had one list of trusted ranges for every header. A visitor who came through Cloudflare could send `True-Client-IP: 1.1.1.1`, and the plugin took `1.1.1.1` as the client. Using one instance per CDN had the same problem when the visitor's own address belonged to the other CDN.

Rate limits, IP allow lists and geoblocking use that address, so a visitor could get past them.

Priority: P2 — visitors can choose their IP when two CDNs share an entrypoint; separate entrypoints avoid it

## Implementation
The new `sources` option gives each CDN its own ranges and headers. The plugin finds the source that contains the address of the connection and reads only its headers. Any other connection is direct traffic, and its own address is the client.

The choice is made once, before `RemoteAddr` is rewritten. `sources` does not start together with the options it replaces, so a leftover setting is reported instead of ignored.

## What this changes
**Operators.** New optional setting `sources`. Each list of ranges can come from its own Kubernetes ConfigMap, and a CDN with its own header no longer needs `forwardedHeaders.trustedIPs` on the entrypoint.

**Admin users.** None.

**Developers.** `Config` gains `Sources`. Configurations without it gave the same results as before in 400,000 random comparisons.

**End users.** None.

## Merge readiness
Ready for review. 1 items remain.

Priority: P2 — visitors can choose their IP when two CDNs share an entrypoint; separate entrypoints avoid it
Reviewed head: 0da2f29
Owner decision: None.

## Review scores
| Measure | Result | What it means |
| --- | --- | --- |
| Overall readiness | 6/6 | Ready |
| CI proof | 6/6 | succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51032704341 |
| Local tests proof | N/A | remote PR — CI proof covers this |
| Review resolution | 6/6 | no open PR comments |

## Verification
| Check | Result | Evidence |
| --- | --- | --- |
| Branch | 2026-12-22-sanitize-forwarded-headers pushed | `git` |
| OpenSpec | resolve-client-ip-by-source | `openspec/` |
| Pull request | https://github.com/david-garcia-garcia/traefik-realip/pull/8 | pr-host |
| CI | build 51032704341 succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51032704341 | https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51032704341 |
| Local tests | passed | handoff.yaml localTests |
| PR comments | no comments | devstate/comments.md |

## Specs
Worktree:
- [core_realip_client-ip_sources](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sanitize-forwarded-headers/openspec/changes/archive/2026-12-22-resolve-client-ip-by-source/proposal.md) — added

Completed:
- [core_realip_client-ip_sources](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sanitize-forwarded-headers/openspec/specs/core_realip_client-ip_sources/spec.md) — added


## Deviations from the ask
None.

## Follow-up issues
- [ ] [User `processHeaders` inherit from the default list](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sanitize-forwarded-headers/knowledge/debt/2026-12-22-default-headers-mix-with-user-list.md) — an entry without `depth` silently uses the leftmost address, which the client can forge.


## How this fits together
Ticket 2026-12-22-sanitize-forwarded-headers on branch 2026-12-22-sanitize-forwarded-headers targeting master; PR https://github.com/david-garcia-garcia/traefik-realip/pull/8; CI build 51032704341 succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51032704341.

## Explore Decisions
None.

## Findings
None.

## Axis review
[Standards](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sanitize-forwarded-headers/devstate/2026/12/2026-12-22-sanitize-forwarded-headers/codereview_standards.md) — 1 total, 0 pending, 1 completed
[Nitpicks](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sanitize-forwarded-headers/devstate/2026/12/2026-12-22-sanitize-forwarded-headers/codereview_nitpicks.md) — 0 total, 0 pending, 0 completed
[Spec](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sanitize-forwarded-headers/devstate/2026/12/2026-12-22-sanitize-forwarded-headers/codereview_spec.md) — 1 total, 0 pending, 1 completed
[Scope](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sanitize-forwarded-headers/devstate/2026/12/2026-12-22-sanitize-forwarded-headers/codereview_scope.md) — 0 total, 0 pending, 0 completed
[Security](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sanitize-forwarded-headers/devstate/2026/12/2026-12-22-sanitize-forwarded-headers/codereview_security.md) — 2 total, 0 pending, 2 completed
[Performance](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sanitize-forwarded-headers/devstate/2026/12/2026-12-22-sanitize-forwarded-headers/codereview_performance.md) — 0 total, 0 pending, 0 completed
[Dead](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sanitize-forwarded-headers/devstate/2026/12/2026-12-22-sanitize-forwarded-headers/codereview_dead.md) — 0 total, 0 pending, 0 completed
[Test coverage](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-sanitize-forwarded-headers/devstate/2026/12/2026-12-22-sanitize-forwarded-headers/codereview_coverage.md) — 1 total, 0 pending, 1 completed


## Agent review details

### Review metrics
| Metric | Value | Why it matters |
| --- | --- | --- |
| Specs in this PR | 2 added / 0 modified | Same list as ## Specs |
| Open reviewer comments walked | 0 FIX / 0 ANSWER / 0 open | Unanswered review is merge risk |
| Reviewed head | 0da2f290f099fab2e271048b4e42a7fa1aac83bc | Card must match the branch you measured |

### Stored data model
None.
