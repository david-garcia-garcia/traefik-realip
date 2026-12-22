## Motivation
A design review ran the plugin in Traefik v3.8.3 and looked for ways to give a backend a forged address, and for choices that could not change after v1.0.0.

The client IP that the plugin publishes could not be forged by a direct visitor. What surrounded it could:

- With `forwardedHeaders.insecure`, a visitor who came through a CDN could send `X-Forwarded-Host` or `X-Forwarded-Tls-Client-Cert`, and the backend received it.
- A direct visitor could send `True-Client-IP: 1.1.1.1`. The plugin ignored it, but the backend received it.
- `allowdirects: false`, a misspelled option, was ignored, and the entrypoint kept accepting direct traffic.
- `X-Real-IP` did not work as a source header. Traefik fills it with the address of the proxy when it is missing, so the proxy became the client and the next header was never read.

Priority: P2 — backends that read those headers can be deceived; a load balancer that sends only one header gives a wrong client

## Implementation
Direct traffic and sources now go through one cleaning. It deletes the forwarded headers and the headers of all the sources, and calculates the basic ones from the connection. Each source lists in `keepForwardedHeaders` the ones that its proxies always overwrite.

An `X-Real-IP` with the address of the connection counts as missing. Unknown options reach the plugin through a field that `mapstructure` fills with whatever matches nothing, and are an error.

The source with the most specific range is selected. The routers that share a configuration share its ranges: with 300 routers and 600 ranges, Traefik answered after 0.4 s instead of 5.4 s, in one local measurement of each.

An address in the ranges of a CDN is still skipped in `X-Forwarded-For`, although it can belong to a visitor, such as a Cloudflare Worker. The guide recommends the header of the CDN.

## What this changes
**Operators.** Breaking. If TLS ends in the load balancer, its source needs `keepForwardedHeaders: [X-Forwarded-Proto]`. Unknown options and repeated ranges stop the routers that use them. With `rewriteRemoteAddr`, remove `ipStrategy.depth` and `excludedIPs` from other middlewares. New options: `requireHeader`, sources without `headers`, and addresses without a prefix.

**Admin users.** None.

**Developers.** None.

**End users.** None.

## Merge readiness
Ready for review. 1 items remain.

Priority: P2 — backends that read those headers can be deceived; a load balancer that sends only one header gives a wrong client
Reviewed head: 62ab772
Owner decision: None.

## Review scores
| Measure | Result | What it means |
| --- | --- | --- |
| Overall readiness | 6/6 | Ready |
| CI proof | 6/6 | succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51100744647 |
| Local tests proof | N/A | remote PR — CI proof covers this |
| Review resolution | 6/6 | no open PR comments |

## Verification
| Check | Result | Evidence |
| --- | --- | --- |
| Branch | 2026-12-22-harden-source-headers pushed | `git` |
| OpenSpec | harden-source-headers | `openspec/` |
| Pull request | https://github.com/david-garcia-garcia/traefik-realip/pull/12 | pr-host |
| CI | build 51100744647 succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51100744647 | https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51100744647 |
| Local tests | passed | handoff.yaml localTests |
| PR comments | no comments | devstate/comments.md |

## Specs
Worktree:
- [core_realip_client-ip_sources](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-harden-source-headers/openspec/changes/archive/2026-12-22-harden-source-headers/proposal.md) — modified

Completed:
- [core_realip_client-ip_sources](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-harden-source-headers/openspec/specs/core_realip_client-ip_sources/spec.md) — modified


## Deviations from the ask
None.

## Follow-up issues
- [ ] [Authenticate a source with a secret header](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-harden-source-headers/knowledge/debt/2026-12-22-authenticate-source-secret-header.md) — The ranges of a CDN are shared by all its customers, so another customer can send a chosen address.


## How this fits together
Ticket 2026-12-22-harden-source-headers on branch 2026-12-22-harden-source-headers targeting master; PR https://github.com/david-garcia-garcia/traefik-realip/pull/12; CI build 51100744647 succeeded https://github.com/david-garcia-garcia/traefik-realip/actions/runs/51100744647.

## Explore Decisions
None.

## Findings
None.

## Axis review
[Standards](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-harden-source-headers/devstate/2026/12/2026-12-22-harden-source-headers/codereview_standards.md) — 0 total, 0 pending, 0 completed
[Nitpicks](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-harden-source-headers/devstate/2026/12/2026-12-22-harden-source-headers/codereview_nitpicks.md) — 0 total, 0 pending, 0 completed
[Spec](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-harden-source-headers/devstate/2026/12/2026-12-22-harden-source-headers/codereview_spec.md) — 2 total, 0 pending, 2 completed
[Scope](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-harden-source-headers/devstate/2026/12/2026-12-22-harden-source-headers/codereview_scope.md) — 0 total, 0 pending, 0 completed
[Security](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-harden-source-headers/devstate/2026/12/2026-12-22-harden-source-headers/codereview_security.md) — 1 total, 0 pending, 1 completed
[Performance](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-harden-source-headers/devstate/2026/12/2026-12-22-harden-source-headers/codereview_performance.md) — 0 total, 0 pending, 0 completed
[Dead](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-harden-source-headers/devstate/2026/12/2026-12-22-harden-source-headers/codereview_dead.md) — 0 total, 0 pending, 0 completed
[Test coverage](https://github.com/david-garcia-garcia/traefik-realip/blob/2026-12-22-harden-source-headers/devstate/2026/12/2026-12-22-harden-source-headers/codereview_coverage.md) — 1 total, 0 pending, 1 completed


## Agent review details

### Review metrics
| Metric | Value | Why it matters |
| --- | --- | --- |
| Specs in this PR | 0 added / 2 modified | Same list as ## Specs |
| Open reviewer comments walked | 0 FIX / 0 ANSWER / 0 open | Unanswered review is merge risk |
| Reviewed head | 62ab772ad6ba33b3595a37c0c2ab17dd33c941dd | Card must match the branch you measured |

### Stored data model
None.
