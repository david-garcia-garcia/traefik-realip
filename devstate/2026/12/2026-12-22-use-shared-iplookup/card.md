## Motivation
The plugin checks every connecting address against `trustedIPs` to decide whether it may believe the client IP headers. It used its own CIDR lookup for that check.

The same lookup is published and tested in `traefik-middleware-utilities`. With two copies, a fix made in one does not reach the other. This repository already had to fix its copy once, when trusting `2a02:26f0::/32` also trusted `42.2.38.240`.

Priority: P3 — internal duplication, with no current user or operator harm

## Implementation
`New` fills an `iplookup.Helper` from the library (v1.0.15), and `isTrustedIP` asks it whether an address is covered. The local lookup is removed. The library is committed in `vendor/`, because Traefik loads plugin dependencies from there.

The old and new lookups gave the same answer on 1,000,000 random addresses. Tests now check the trust rules through the plugin.

## What this changes
**Operators.** None.

**Admin users.** None.

**Developers.** The lookup now comes from `traefik-middleware-utilities`. To update it, raise the version in `go.mod` and run `go mod vendor`. The exported `IpLookupHelper` type and its constructors are gone.

**End users.** None.

## Merge readiness
Ready for review. 0 items remain.

Priority: P3 — internal duplication, with no current user or operator harm
Reviewed head: e0c4ee9
Owner decision: Required. See Explore Decisions.

## Review scores
| Measure | Result | What it means |
| --- | --- | --- |
| Overall readiness | 6/6 | Ready |
| CI proof | 6/6 | succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51020547805 |
| Local tests proof | N/A | remote PR — CI proof covers this |
| Review resolution | 6/6 | no open PR comments |

## Verification
| Check | Result | Evidence |
| --- | --- | --- |
| Branch | 2026-12-22-use-shared-iplookup pushed | `git` |
| OpenSpec | use-shared-iplookup | `openspec/` |
| Pull request | https://github.com/david-garcia-garcia/traefik-realip/pull/6 | pr-host |
| CI | build 51020547805 succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51020547805 | https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51020547805 |
| Local tests | passed | handoff.yaml localTests |
| PR comments | no comments | devstate/comments.md |

## Specs
None.

## Deviations from the ask
None.

## Follow-up issues
None.

## How this fits together
Ticket 2026-12-22-use-shared-iplookup on branch 2026-12-22-use-shared-iplookup targeting master; PR https://github.com/david-garcia-garcia/traefik-realip/pull/6; CI build 51020547805 succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51020547805.

## Explore Decisions
| Question | Rank | Decision | By |
| --- | --- | --- | --- |
| Is the exported `IpLookupHelper` used by other modules? | bounded asked — 2 production call sites found in this repository; `requirement.md` Desired removes the custom lookup | assumed — no. This module is a Traefik plugin, not a library. Remove it without an alias. | explore |


## Findings
None.

## Axis review
[Standards](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-use-shared-iplookup/devstate/2026/12/2026-12-22-use-shared-iplookup/codereview_standards.md) — 0 total, 0 pending, 0 completed
[Nitpicks](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-use-shared-iplookup/devstate/2026/12/2026-12-22-use-shared-iplookup/codereview_nitpicks.md) — 0 total, 0 pending, 0 completed
[Spec](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-use-shared-iplookup/devstate/2026/12/2026-12-22-use-shared-iplookup/codereview_spec.md) — 0 total, 0 pending, 0 completed
[Scope](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-use-shared-iplookup/devstate/2026/12/2026-12-22-use-shared-iplookup/codereview_scope.md) — 0 total, 0 pending, 0 completed
[Security](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-use-shared-iplookup/devstate/2026/12/2026-12-22-use-shared-iplookup/codereview_security.md) — 0 total, 0 pending, 0 completed
[Performance](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-use-shared-iplookup/devstate/2026/12/2026-12-22-use-shared-iplookup/codereview_performance.md) — 0 total, 0 pending, 0 completed
[Dead](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-use-shared-iplookup/devstate/2026/12/2026-12-22-use-shared-iplookup/codereview_dead.md) — 0 total, 0 pending, 0 completed
[Test coverage](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-use-shared-iplookup/devstate/2026/12/2026-12-22-use-shared-iplookup/codereview_coverage.md) — 0 total, 0 pending, 0 completed


## Agent review details

### Review metrics
| Metric | Value | Why it matters |
| --- | --- | --- |
| Specs in this PR | none | Same list as ## Specs |
| Open reviewer comments walked | 0 FIX / 0 ANSWER / 0 open | Unanswered review is merge risk |
| Reviewed head | e0c4ee90a1f43308739e1892adf70619677d06a0 | Card must match the branch you measured |

### Stored data model
None.
