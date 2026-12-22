# Fix the findings of the design review before v1.0.0

A design review compared the plugin with other Traefik plugins, nginx, Caddy and Envoy, and ran it in Traefik v3.8.3.
Fix all its findings in one pull request.

Faults:
1. `X-Real-IP` as a source header gives the address of the proxy, because Traefik fills it when it is missing. The next header is never read.
2. A misspelled option is ignored. `allowdirects: false` accepts direct traffic.
3. The `X-Forwarded-*` headers of a source reach the backend, even when the visitor forged them.
4. The headers of other sources reach the backend, on direct traffic too.
5. With another `clientIPHeader`, the `X-Real-IP` sent by a visitor of a source reaches the backend.
6. A request of a source without a valid header continues with the address of the proxy. There is no way to reject it.
7. In `X-Forwarded-For`, when the address added by the proxy is in `trustedIPs`, the one on its left is used. The visitor can write it.
8. An IPv6 address followed by a port, without brackets, is read as another address. One in brackets without a port is discarded.
9. The variants of the plugin's own headers (`X_Real_IP`, `X.Real.IP`) reach the backend.

Contract, before v1.0.0:
- When the ranges of two sources overlap, the first one wins without a warning. The most specific range must win, and the same range twice must be an error.
- Clean the headers of a source by default, with an explicit list of the ones to keep.

Also:
- A source without headers, to accept an office or a health check with `allowDirect: false`.
- Addresses without a prefix in `trustedIPs`.
- Every router builds its own copy of the ranges: 300 routers with 600 ranges took 5.5 s to start, and 0.5 s with 20 ranges.

Later, not in this change: authenticating a source with a secret header, chains of a CDN and an HTTP load balancer, the `Forwarded` header, and downloading the ranges.
