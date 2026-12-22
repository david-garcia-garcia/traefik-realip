# Design

## Context

The plugin fills the lookup once in `New` and only reads it afterwards. Traefik runs plugins in Yaegi, which reads dependencies from `vendor/`.

## Goals / Non-Goals

- Goal: use the shared lookup and trust exactly the same addresses.
- Non-goal: accept bare addresses in `trustedIPs`.

## Decisions

- Call `AddCIDR` with empty metadata. `AddEntry` would start accepting bare addresses.
- Keep the check in `isTrustedIP`, so its callers do not change.
- Pin the released version v1.0.15.

## Risks / Trade-offs

- The library takes a read lock on every lookup, which the plugin does not need.
- Library fixes arrive only when the version is raised and `vendor/` is refreshed.
