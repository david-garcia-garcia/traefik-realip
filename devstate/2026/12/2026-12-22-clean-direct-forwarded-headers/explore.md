# Explore
## Concepts
- `Plugin.ServeHTTP` (`plugin.go`): knows whether the connection is direct.
- Outside facts used: Traefik v3.8.3 `forwarded_header.go`.
  - On an entrypoint that does not trust the connection, it deletes a fixed list of headers and their variants with underscores, and then fills the basic ones.
  - It always overwrites `X-Forwarded-Server`.
  - It writes `X-Scheme` and `X-Forwarded-Scheme` only with `addXForwardedSchemeHeaders`.

## Decisions
- Chosen: the same list and the same calculation as Traefik.
- Chosen: `X-Scheme` and `X-Forwarded-Scheme` are corrected when present. The plugin cannot know whether Traefik wrote them.
- Chosen: `X-Real-Ip` gets the address of the connection, also when `clientIPHeader` is another header.
- Rejected: an option to disable it. There is no reason to believe an unknown connection.
- Live contract: the forwarded headers of direct traffic.

## Open questions
- Q: Are the headers of a source cleaned too?
  Rank: additive incidental — no line of `requirement.md` asks for it
  Decision: assumed — no. They may be needed, and `trustedIPs` does not clean them either. Documented.
  By: explore
