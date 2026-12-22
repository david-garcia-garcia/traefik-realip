# Design

## Context

Without `insecure`, Traefik cleans the forwarded headers of untrusted connections before the plugin runs.

## Goals / Non-Goals

- Goal: direct traffic leaves the same headers with and without `insecure`.
- Non-goal: protect what reads the headers before the plugin, such as router rules and traces.

## Decisions

- Use the list and the calculation of Traefik v3.8.3, so both paths give the same result.
- Reset the headers before rejecting too, so that the access log does not show forged ones.
- Do not clean the headers of a source. Some setups need them.

## Risks / Trade-offs

- A new forwarded header in a later version of Traefik would not be in the list.
- Middlewares that run before the plugin lose the forwarded headers they add to direct traffic.
