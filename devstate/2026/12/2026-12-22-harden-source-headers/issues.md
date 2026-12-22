# Issues

- [ ] note large  `knowledge/debt/2026-12-22-authenticate-source-secret-header.md`
  Why: The ranges of a CDN are shared by all its customers, so another customer can send a chosen address.
- [ ] note large  `knowledge/debt/2026-12-22-chain-cdn-and-http-load-balancer.md`
  Why: Every connection comes from the load balancer, so the sources of the CDNs cannot be told apart.
- [ ] note large  `knowledge/debt/2026-12-22-read-standard-forwarded-header.md`
  Why: Proxies that only send the Forwarded header of RFC 7239 cannot be used.
- [ ] note large  `knowledge/debt/2026-12-22-download-published-ranges.md`
  Why: The ranges change, and operators need a scheduled job to update them.
