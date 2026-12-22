# Resolve the client IP by source

One entrypoint can receive direct traffic, traffic from Akamai (`True-Client-IP`) and traffic from Cloudflare (`CF-Connecting-IP`). Tie each header to the proxies that are allowed to send it, with one list of trusted ranges per source.

- Each `trustedIPs` list can come from its own Kubernetes ConfigMap.
- The guide covers an entrypoint where Akamai does not send `True-Client-IP`, so `X-Forwarded-For` has to be used.
- Review the README so that it is easy to understand.

This replaces the first idea for this branch, cleaning the `X-Forwarded-*` headers in the plugin.
