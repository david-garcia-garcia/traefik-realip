## Motivation
With `rewriteRemoteAddr`, the address of the connection becomes the client. After that, nothing in the request says which proxy it came through. Only the access log of Traefik keeps it.

The guide also said that the CrowdSec bouncer may need no settings. Its current version reads `X-Forwarded-For` by default, where a visitor can write.

Priority: P3 — the proxy address is lost after the rewrite; the access log still has it

## Implementation
The diagnostics header now ends with `peer`, the address of the connection. It is written on every request, so the format does not depend on the settings.

## What this changes
**Operators.** The diagnostics header has a new key, for example `source=akamai, ip=True-Client-IP, peer=198.51.100.20`. The CrowdSec bouncer needs `ForwardedHeadersCustomName`. The guide also explains when `rewriteRemoteAddr` is needed, and how Traefik applies a ConfigMap change.

**Admin users.** None.

**Developers.** Backends can read the address of the proxy from that header.

**End users.** None.

## Merge readiness
Ready for review. 0 items remain.

Priority: P3 — the proxy address is lost after the rewrite; the access log still has it
Reviewed head: 403c8b8
Owner decision: None.

## Review scores
| Measure | Result | What it means |
| --- | --- | --- |
| Overall readiness | 6/6 | Ready |
| CI proof | 6/6 | succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51059348469 |
| Local tests proof | N/A | remote PR — CI proof covers this |
| Review resolution | 6/6 | no open PR comments |

## Verification
| Check | Result | Evidence |
| --- | --- | --- |
| Branch | 2026-12-22-diagnostics-peer pushed | `git` |
| OpenSpec | add-peer-to-diagnostics | `openspec/` |
| Pull request | https://github.com/david-garcia-garcia/traefik-realip/pull/11 | pr-host |
| CI | build 51059348469 succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51059348469 | https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51059348469 |
| Local tests | passed | handoff.yaml localTests |
| PR comments | no comments | devstate/comments.md |

## Specs
Worktree:
- [core_realip_client-ip_sources](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-diagnostics-peer/openspec/changes/archive/2026-12-22-add-peer-to-diagnostics/proposal.md) — modified

Completed:
- [core_realip_client-ip_sources](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-diagnostics-peer/openspec/specs/core_realip_client-ip_sources/spec.md) — modified


## Deviations from the ask
None.

## Follow-up issues
None.

## How this fits together
Ticket 2026-12-22-diagnostics-peer on branch 2026-12-22-diagnostics-peer targeting master; PR https://github.com/david-garcia-garcia/traefik-realip/pull/11; CI build 51059348469 succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51059348469.

## Explore Decisions
None.

## Findings
None.

## Axis review
[Standards](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-diagnostics-peer/devstate/2026/12/2026-12-22-diagnostics-peer/codereview_standards.md) — 0 total, 0 pending, 0 completed
[Nitpicks](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-diagnostics-peer/devstate/2026/12/2026-12-22-diagnostics-peer/codereview_nitpicks.md) — 0 total, 0 pending, 0 completed
[Spec](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-diagnostics-peer/devstate/2026/12/2026-12-22-diagnostics-peer/codereview_spec.md) — 0 total, 0 pending, 0 completed
[Scope](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-diagnostics-peer/devstate/2026/12/2026-12-22-diagnostics-peer/codereview_scope.md) — 0 total, 0 pending, 0 completed
[Security](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-diagnostics-peer/devstate/2026/12/2026-12-22-diagnostics-peer/codereview_security.md) — 0 total, 0 pending, 0 completed
[Performance](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-diagnostics-peer/devstate/2026/12/2026-12-22-diagnostics-peer/codereview_performance.md) — 0 total, 0 pending, 0 completed
[Dead](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-diagnostics-peer/devstate/2026/12/2026-12-22-diagnostics-peer/codereview_dead.md) — 0 total, 0 pending, 0 completed
[Test coverage](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-diagnostics-peer/devstate/2026/12/2026-12-22-diagnostics-peer/codereview_coverage.md) — 0 total, 0 pending, 0 completed


## Agent review details

### Review metrics
| Metric | Value | Why it matters |
| --- | --- | --- |
| Specs in this PR | 0 added / 2 modified | Same list as ## Specs |
| Open reviewer comments walked | 0 FIX / 0 ANSWER / 0 open | Unanswered review is merge risk |
| Reviewed head | 403c8b86ef7c125d306ccb07d4a98d61873b4772 | Card must match the branch you measured |

### Stored data model
None.
