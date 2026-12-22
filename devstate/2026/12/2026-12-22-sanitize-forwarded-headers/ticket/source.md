# Clean the X-Forwarded-* headers in realip

Give realip coverage for the gaps left when the entrypoint uses `forwardedHeaders.insecure: true` instead of `forwardedHeaders.trustedIPs`, so the trusted ranges live only in the plugin:

- `X-Forwarded-Proto`, `-Host` and `-Port` written by an untrusted client must not get through. They are recalculated.
- `X-Forwarded-Prefix`, `-Uri`, `-Method` and `X-Forwarded-Tls-Client-Cert` (and `-Info`) written by an untrusted client must not get through.
- `X-Forwarded-For` is dropped once the client IP is resolved, so the backend only gets the right address.
