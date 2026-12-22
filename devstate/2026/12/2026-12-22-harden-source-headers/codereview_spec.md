# Spec

1. [wrong] Diagnostics in an address header — `plugin.go` `validateOutput` — `diagnosticsHeader: X-Real-IP` with another `clientIPHeader` broke "X-Real-IP SHALL be the client IP"
   Fix: Refuse a diagnostics header that is a forwarded header, or a variant of the client IP header
   Status: done
   Argument: `validateOutput` compares plain names, with two validation cases.
2. [judgement] Effect on `ipStrategy` not documented — `docs/client-ip.md` — with the rewrite, `depth` and `excludedIPs` find no `X-Forwarded-For`
   Fix: Document it, also in the upgrade steps
   Status: done
   Argument: added to `README.md` and `docs/client-ip.md`, with `notAppendXForwardedFor` and the use of a single instance.
