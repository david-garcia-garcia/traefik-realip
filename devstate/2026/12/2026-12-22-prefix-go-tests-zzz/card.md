## Motivation
The plugin's Go tests live in the same root folder as its production files. In an alphabetical listing, `iplookup_test.go`, `plugin_test.go` and `resolution_test.go` appear mixed with the files they test.

This makes the production files harder to pick out. The repository also had no OpenSpec structure or workflow settings for later changes.

Priority: P3 — tests and internal clarity, with no current user or operator harm

## Implementation
The three Go test files are renamed with a `zzz_` prefix and their contents are unchanged. Go finds tests by the `_test.go` suffix, so the same 15 tests still run. The change also adds the initial `openspec/` structure and `knowledge/opendev.json`.

## What this changes
**Operators.** None.
**Admin users.** None.
**Developers.** Go test files are now named `zzz_*_test.go`. Name new test files the same way, because nothing checks the prefix automatically.
**End users.** None.

## Merge readiness
In progress. 0 items remain.

Priority: P3 — tests and internal clarity, with no current user or operator harm
Reviewed head: 199cadd
Owner decision: None.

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
| Branch | 2026-12-22-prefix-go-tests-zzz pushed | `git` |
| OpenSpec | prefix-go-test-files | `openspec/` |
| Pull request | https://github.com/david-garcia-garcia/traefik-realip/pull/5 | pr-host |
| CI | not seen | caller omitted CI snapshot |
| Local tests | passed | handoff.yaml localTests |
| PR comments | no comments | devstate/comments.md |

## Specs
None.

## Deviations from the ask
None.

## Follow-up issues
None.

## How this fits together
Ticket 2026-12-22-prefix-go-tests-zzz on branch 2026-12-22-prefix-go-tests-zzz targeting master; PR https://github.com/david-garcia-garcia/traefik-realip/pull/5; CI not seen.

## Explore Decisions
None.

## Findings
None.

## Axis review
[Standards](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-prefix-go-tests-zzz/devstate/2026/12/2026-12-22-prefix-go-tests-zzz/codereview_standards.md) — 0 total, 0 pending, 0 completed
[Nitpicks](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-prefix-go-tests-zzz/devstate/2026/12/2026-12-22-prefix-go-tests-zzz/codereview_nitpicks.md) — 0 total, 0 pending, 0 completed
[Spec](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-prefix-go-tests-zzz/devstate/2026/12/2026-12-22-prefix-go-tests-zzz/codereview_spec.md) — 0 total, 0 pending, 0 completed
[Scope](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-prefix-go-tests-zzz/devstate/2026/12/2026-12-22-prefix-go-tests-zzz/codereview_scope.md) — 0 total, 0 pending, 0 completed
[Security](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-prefix-go-tests-zzz/devstate/2026/12/2026-12-22-prefix-go-tests-zzz/codereview_security.md) — 0 total, 0 pending, 0 completed
[Performance](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-prefix-go-tests-zzz/devstate/2026/12/2026-12-22-prefix-go-tests-zzz/codereview_performance.md) — 0 total, 0 pending, 0 completed
[Dead](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-prefix-go-tests-zzz/devstate/2026/12/2026-12-22-prefix-go-tests-zzz/codereview_dead.md) — 0 total, 0 pending, 0 completed
[Test coverage](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-prefix-go-tests-zzz/devstate/2026/12/2026-12-22-prefix-go-tests-zzz/codereview_coverage.md) — 0 total, 0 pending, 0 completed


## Agent review details

### Review metrics
| Metric | Value | Why it matters |
| --- | --- | --- |
| Specs in this PR | none | Same list as ## Specs |
| Open reviewer comments walked | 0 FIX / 0 ANSWER / 0 open | Unanswered review is merge risk |
| Reviewed head | 199cadd779090312a48f973264b21fd788159995 | Card must match the branch you measured |

### Stored data model
None.
