## Motivation
Not yet.

## Implementation
Not yet.

## What this changes
**Operators.** None.

**Admin users.** None.

**Developers.** None.

**End users.** None.

## Merge readiness
In progress. 0 items remain.

Priority: unknown — motivation not written
Reviewed head: 8aabb9b
Owner decision: Required. See Explore Decisions.

## Review scores
| Measure | Result | What it means |
| --- | --- | --- |
| Overall readiness | 1/6 | Not ready |
| CI proof | 1/6 | not seen |
| Local tests proof | N/A | remote PR — CI proof covers this |
| Review resolution | 6/6 | no open PR comments |

## Verification
| Check | Result | Evidence |
| --- | --- | --- |
| Branch | 2026-12-22-clean-direct-forwarded-headers pushed | `git` |
| OpenSpec | reset-direct-forwarded-headers | `openspec/` |
| Pull request | https://github.com/david-garcia-garcia/traefik-realip/pull/10 | pr-host |
| CI | not seen | caller omitted CI snapshot |
| Local tests | passed | handoff.yaml localTests |
| PR comments | no comments | devstate/comments.md |

## Specs
Worktree:
- [core_realip_client-ip_sources](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-clean-direct-forwarded-headers/openspec/changes/reset-direct-forwarded-headers/proposal.md) — modified


## Deviations from the ask
None.

## Follow-up issues
None.

## How this fits together
Ticket 2026-12-22-clean-direct-forwarded-headers on branch 2026-12-22-clean-direct-forwarded-headers targeting master; PR https://github.com/david-garcia-garcia/traefik-realip/pull/10; CI not seen.

## Explore Decisions
| Question | Rank | Decision | By |
| --- | --- | --- | --- |
| Are the headers of a source cleaned too? | additive incidental — no line of `requirement.md` asks for it | assumed — no. They may be needed, and `trustedIPs` does not clean them either. Documented. | explore |


## Findings
None.

## Axis review
None.

## Agent review details

### Review metrics
| Metric | Value | Why it matters |
| --- | --- | --- |
| Specs in this PR | 0 added / 1 modified | Same list as ## Specs |
| Open reviewer comments walked | 0 FIX / 0 ANSWER / 0 open | Unanswered review is merge risk |
| Reviewed head | 8aabb9ba1f37ff9cc923b58c22fb9e40006becd4 | Card must match the branch you measured |

### Stored data model
None.
