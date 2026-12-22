## Motivation
Some proxies only send the client IP in `X-Forwarded-For`. Traefik deletes that header unless the entrypoint trusts the proxy, so its ranges were needed twice: in the plugin, and in the static configuration, where a change needs a restart.

`forwardedHeaders.insecure: true` avoids the second list, but it lets everything through. A visitor who connected directly could send `X-Forwarded-Proto: https` or a false client certificate, and the backend received them.

Priority: P3 — ranges must be kept in two places; the second list still works

## Implementation
When a connection matches no source, the plugin does what Traefik does on an entrypoint that trusts nobody. It deletes the same headers, and calculates the protocol, host and port from the connection.

An integration test sends the same forged request to an entrypoint with `insecure` and to one without it, and compares what the backend receives.

Router rules, traces and requests without a router still see the forged headers, because they run before the plugin. The guide explains it.

## What this changes
**Operators.** Proxies that only send `X-Forwarded-For` can use `insecure: true`, and their ranges stay only in the plugin. The plugin must be the first middleware of the entrypoint. Proxies that send `X-Forwarded-*` must be in a source, or those headers are lost.

**Admin users.** None.

**Developers.** None.

**End users.** None.

## Merge readiness
Ready for review. 0 items remain.

Priority: P3 — ranges must be kept in two places; the second list still works
Reviewed head: bf68072
Owner decision: Required. See Explore Decisions.

## Review scores
| Measure | Result | What it means |
| --- | --- | --- |
| Overall readiness | 6/6 | Ready |
| CI proof | 6/6 | succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51044304066 |
| Local tests proof | N/A | remote PR — CI proof covers this |
| Review resolution | 6/6 | no open PR comments |

## Verification
| Check | Result | Evidence |
| --- | --- | --- |
| Branch | 2026-12-22-clean-direct-forwarded-headers pushed | `git` |
| OpenSpec | reset-direct-forwarded-headers | `openspec/` |
| Pull request | https://github.com/david-garcia-garcia/traefik-realip/pull/10 | pr-host |
| CI | build 51044304066 succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51044304066 | https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51044304066 |
| Local tests | passed | handoff.yaml localTests |
| PR comments | no comments | devstate/comments.md |

## Specs
Worktree:
- [core_realip_client-ip_sources](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-clean-direct-forwarded-headers/openspec/changes/archive/2026-12-22-reset-direct-forwarded-headers/proposal.md) — modified

Completed:
- [core_realip_client-ip_sources](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-clean-direct-forwarded-headers/openspec/specs/core_realip_client-ip_sources/spec.md) — modified


## Deviations from the ask
None.

## Follow-up issues
None.

## How this fits together
Ticket 2026-12-22-clean-direct-forwarded-headers on branch 2026-12-22-clean-direct-forwarded-headers targeting master; PR https://github.com/david-garcia-garcia/traefik-realip/pull/10; CI build 51044304066 succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51044304066.

## Explore Decisions
| Question | Rank | Decision | By |
| --- | --- | --- | --- |
| Are the headers of a source cleaned too? | additive incidental — no line of `requirement.md` asks for it | assumed — no. They may be needed, and `trustedIPs` does not clean them either. Documented. | explore |


## Findings
None.

## Axis review
[Standards](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-clean-direct-forwarded-headers/devstate/2026/12/2026-12-22-clean-direct-forwarded-headers/codereview_standards.md) — 0 total, 0 pending, 0 completed
[Nitpicks](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-clean-direct-forwarded-headers/devstate/2026/12/2026-12-22-clean-direct-forwarded-headers/codereview_nitpicks.md) — 0 total, 0 pending, 0 completed
[Spec](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-clean-direct-forwarded-headers/devstate/2026/12/2026-12-22-clean-direct-forwarded-headers/codereview_spec.md) — 0 total, 0 pending, 0 completed
[Scope](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-clean-direct-forwarded-headers/devstate/2026/12/2026-12-22-clean-direct-forwarded-headers/codereview_scope.md) — 0 total, 0 pending, 0 completed
[Security](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-clean-direct-forwarded-headers/devstate/2026/12/2026-12-22-clean-direct-forwarded-headers/codereview_security.md) — 0 total, 0 pending, 0 completed
[Performance](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-clean-direct-forwarded-headers/devstate/2026/12/2026-12-22-clean-direct-forwarded-headers/codereview_performance.md) — 0 total, 0 pending, 0 completed
[Dead](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-clean-direct-forwarded-headers/devstate/2026/12/2026-12-22-clean-direct-forwarded-headers/codereview_dead.md) — 0 total, 0 pending, 0 completed
[Test coverage](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-clean-direct-forwarded-headers/devstate/2026/12/2026-12-22-clean-direct-forwarded-headers/codereview_coverage.md) — 0 total, 0 pending, 0 completed


## Agent review details

### Review metrics
| Metric | Value | Why it matters |
| --- | --- | --- |
| Specs in this PR | 0 added / 2 modified | Same list as ## Specs |
| Open reviewer comments walked | 0 FIX / 0 ANSWER / 0 open | Unanswered review is merge risk |
| Reviewed head | bf68072f91d358e4b7638ecdd902a972b26c33c5 | Card must match the branch you measured |

### Stored data model
None.
