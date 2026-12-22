# Explore
## Concepts
- `Plugin.ServeHTTP` (`plugin.go`): decides trust, resolves the IP, writes the header and `RemoteAddr`.
- `Plugin.extractRealIP` (`plugin.go`): walks the headers. One production call site.
- `Plugin.rightmostUntrusted` (`plugin.go`): walks one header from the right. One production call site.
- Reproduce, with the current plugin, trusted lists for two CDNs and a forged `1.1.1.1`:
  - One list with both headers: a visitor through the second CDN is resolved as `1.1.1.1`.
  - Two chained instances: a visitor through the first CDN, with an address of the second, is resolved as `1.1.1.1`.
  - One list and `X-Forwarded-For`: same result as the chained instances.
- Outside facts used: Traefik v3.8.3 source.
  - `loadConfigMapValues` replaces ConfigMap references at any depth, including inside lists.
  - The entrypoint without `forwardedHeaders` settings deletes `X-Forwarded-*` and `X-Real-Ip`. It leaves `True-Client-IP` and `CF-Connecting-IP`.
  - Plugin settings are decoded over the defaults. An entry without `depth` inherits `-1`. Older Traefik versions (v3.5.0) also keep the default entries after a shorter list; v3.8.3 does not.

## Decisions
- Chosen: `sources`, resolved once from the address of the connection.
- Chosen: the first source that contains the address wins.
- Chosen: the address of the connection is the fallback of every source, so it never has to be listed.
- Chosen: a source only yields valid IP addresses.
- Rejected: cleaning `X-Forwarded-*` with an insecure entrypoint. Router rules, traces and requests without a router would still see forged headers.
- Rejected: chaining one instance per CDN. It can be forged, see Reproduce.
- Live contract: which address is the client IP when `sources` is set.

## Open questions
- Q: Who owns the client address?
  Rank: additive asked — new option; `requirement.md` Desired names it
  Decision: resolved — this plugin. Later middlewares reuse `RemoteAddr`, and backends reuse the header.
  By: explore
- Q: What happens when `sources` is combined with `trustAll`, `trustedIPs` or `processHeaders`?
  Rank: additive asked — only affects configurations that set `sources`; `requirement.md` Desired "Only that source's headers are read"
  Decision: assumed — it does not start. Ignoring those options would hide a mistake.
  By: explore
- Q: Should user entries stop inheriting from the default `processHeaders`'s list?
  Rank: additive incidental — nothing changes here; no line of `requirement.md` asks for it
  Decision: assumed — not in this change, because it would alter existing installations. `sources` has no defaults, so it is not affected. Documented and noted as debt.
  By: explore
