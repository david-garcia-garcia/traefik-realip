# Traefik RealIP Plugin

[![Build Status](https://github.com/david-garcia-garcia/traefik-realip/actions/workflows/ci.yml/badge.svg)](https://github.com/david-garcia-garcia/traefik-realip/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/david-garcia-garcia/traefik-realip)](https://goreportcard.com/report/github.com/david-garcia-garcia/traefik-realip)
[![Latest GitHub release](https://img.shields.io/github/v/release/david-garcia-garcia/traefik-realip?sort=semver)](https://github.com/david-garcia-garcia/traefik-realip/releases/latest)
[![License](https://img.shields.io/badge/license-Apache%202.0-brightgreen.svg)](LICENSE)

Finds the real IP address of the client when Traefik is behind a CDN or a load balancer, **once**, so that nothing after it has to do it again.

```
visitor ──► CDN ──► Traefik: realip ──► geoblock, CrowdSec, rateLimit ──► WAF, application
                             │
                             ├─ X-Real-IP   the client, for backends and logs
                             └─ RemoteAddr  the client, for the other middlewares (optional)
```

Without it, every middleware and every backend needs its own list of trusted proxies and its own way of reading `X-Forwarded-For`.

> [!IMPORTANT]
> Upgrading from any beta? Some configurations need changes. Read [Upgrading](#upgrading) first.

## Contents

- [Install](#install)
- [Choose your setup](#choose-your-setup)
- [Options](#options)
- [How the IP is chosen](#how-the-ip-is-chosen)
- [Diagnostics](#diagnostics)
- [Checks before production](#checks-before-production)
- [Troubleshooting](#troubleshooting)
- [Upgrading](#upgrading)
- [Development](#development)

For the reasons behind each recommendation, Kubernetes ConfigMaps, and the settings of each consumer, read the guide:
**[Client IP addresses behind a proxy](docs/client-ip.md)**.

## Install

Add the plugin to the static configuration, with a version from the [releases page](https://github.com/david-garcia-garcia/traefik-realip/releases):

```yaml
experimental:
  plugins:
    realip:
      moduleName: github.com/david-garcia-garcia/traefik-realip
      version: vX.Y.Z
```

Then make it the **first** middleware of the entrypoint, so that no router can skip it:

```yaml
entryPoints:
  websecure:
    address: ":443"
    http:
      aliasHeadersStrategy: delete   # Traefik v3.7.12 or later
      middlewares:
        - realip@file
```

<details>
<summary>Install as a local plugin</summary>

```yaml
experimental:
  localPlugins:
    realip:
      moduleName: github.com/david-garcia-garcia/traefik-realip
```

Clone the repository in `/plugins-local/src/github.com/david-garcia-garcia/traefik-realip` inside the Traefik container.

</details>

## Choose your setup

| What reaches the entrypoint | Setup |
|---|---|
| One or more CDNs that send their own header, with or without direct traffic | [Sources](#cdns-and-direct-traffic) |
| A proxy that only sends `X-Forwarded-For` | [X-Forwarded-For](#only-x-forwarded-for) |
| Only direct traffic | You do not need this plugin: `RemoteAddr` is already the client |

The IP ranges in the examples are not real. Use the ones that your provider publishes.

### CDNs and direct traffic

`sources` ties each header to the proxies that are allowed to send it:

```yaml
http:
  middlewares:
    realip:
      plugin:
        realip:
          rewriteRemoteAddr: true
          sources:
            - name: akamai
              trustedIPs:
                - "198.51.100.0/24"
              headers:
                - True-Client-IP
            - name: cloudflare
              trustedIPs:
                - "192.0.2.0/24"
              headers:
                - CF-Connecting-IP
```

| The connection comes from | Client IP |
|---|---|
| The Akamai ranges | `True-Client-IP`. Any other header is ignored |
| The Cloudflare ranges | `CF-Connecting-IP`. Any other header is ignored |
| Anywhere else | The address of the connection. Every header is ignored. You can also [reject it](#only-the-cdn) |

Traefik does not touch those two headers, so the entrypoint needs no `forwardedHeaders` settings and the ranges live only here.
The CDN must connect to Traefik over HTTPS, because its `X-Forwarded-Proto` and `X-Forwarded-Host` are ignored.
See [what this setup requires](docs/client-ip.md#recommended-setup).

### Only X-Forwarded-For

This is also the setup for a load balancer that sends `X-Real-IP`. Traefik deletes both headers before the plugin can read them. `insecure: true` turns that off, and the plugin decides who to believe instead:

```yaml
# Static configuration
entryPoints:
  websecure:
    address: ":443"
    forwardedHeaders:
      insecure: true     # only safe with realip as the first middleware
    http:
      aliasHeadersStrategy: delete
      middlewares:
        - realip@file
```

```yaml
# Dynamic configuration
http:
  middlewares:
    realip:
      plugin:
        realip:
          rewriteRemoteAddr: true
          sources:
            - name: load-balancer
              trustedIPs:
                - "198.51.100.0/24"
              headers:
                - X-Forwarded-For
              # Only if the load balancer ends TLS and always overwrites this header:
              # keepForwardedHeaders:
              #   - X-Forwarded-Proto
```

The `X-Forwarded-*` headers that arrive are deleted, as they would be without `insecure`, except the ones in `keepForwardedHeaders`. The ranges are only in the
plugin, so they can change without restarting Traefik. [What `insecure` leaves uncovered](docs/client-ip.md#what-insecure-leaves-uncovered).

The plugin reads the header from the right and skips the addresses in `trustedIPs`, so what the visitor writes on the left is never used.
[Why the leftmost address is wrong](docs/client-ip.md#why-the-leftmost-ip-is-wrong).

### Only the CDN

If an entrypoint should only receive traffic from your CDN, reject everything else:

```yaml
          allowDirect: false
          rejectStatusCode: 470     # optional, 403 by default
```

A code that nothing else uses makes these rejections easy to count. The [diagnostics header](#diagnostics) gives the reason in the access log.

- **Keep the ranges up to date.** Visitors who arrive through a CDN server that is not in the list are rejected too.
- **Health checks** and offices that connect straight to this entrypoint are rejected as well. To accept them, add a source without `headers`:

  ```yaml
            - name: office
              trustedIPs:
                - "203.0.113.50"
  ```
- **Requests of the CDN without its header** are accepted with the address of the CDN. To reject them too, set `requireHeader: true` in its source.
  It also rejects the health checks of a load balancer that arrive without the header.

## Options

| Option | Default | Description |
|---|---|---|
| `sources` | none | Required. List of [sources](#sources) |
| `clientIPHeader` | `X-Real-IP` | Header where the client IP is written. This is the one that your WAF and your application must read |
| `rewriteRemoteAddr` | `false` | Also write the client IP in `RemoteAddr`, so that `rateLimit`, `ipAllowList` and other middlewares use it. [Details](docs/client-ip.md#what-rewriteremoteaddr-changes) |
| `allowDirect` | `true` | `false` rejects the connections that match no source |
| `rejectStatusCode` | `403` | Status code of those rejections, from 400 to 599 |
| `diagnosticsHeader` | `X-Real-IP-Diagnostics` | Header where the plugin explains [how it chose the IP](#diagnostics). `""` disables it |
| `enabled` | `true` | `false` passes every request through unchanged |

### Sources

| Field | Description |
|---|---|
| `name` | Required. Letters, digits, `-` and `_`. It appears in the diagnostics header. `direct` is reserved |
| `trustedIPs` | Required. CIDR ranges, or single addresses, of the proxies |
| `headers` | Headers to read when the connection comes from those ranges, in order. Without any, the client is the address of the connection |
| `requireHeader` | `true` rejects the requests without a valid address in `headers`, with `rejectStatusCode`. `false` by default |
| `keepForwardedHeaders` | `X-Forwarded-*` headers that reach the backend as they arrive. List only the ones that these proxies always overwrite. None by default |

`trustedIPs` is a list of CIDRs, or a block of text with one range per line and `#` comments. That makes it possible to
[read each list from a Kubernetes ConfigMap](docs/client-ip.md#kubernetes-ranges-in-a-configmap).

If two sources contain the same address, the one with the most specific range is used. The same range in two sources is an error, and so is an option that does not exist.

## How the IP is chosen

1. The plugin looks at the address of the connection, which cannot be forged, and finds the source that contains it.
2. It reads the headers of that source, in order. In each one it starts at the right and takes the first address that is not in the `trustedIPs` of the source.
   A header without a valid address is skipped.
3. If no header is left, the client is the address of the connection. With `requireHeader: true`, the request is rejected.
4. If no source contains the connection, it is direct traffic: every header is ignored, and the client is the address of the connection. With `allowDirect: false`, it is rejected.

Then it cleans the request, so that the backend only receives headers that it can believe:

- `clientIPHeader`, `diagnosticsHeader` and `X-Real-IP` are always overwritten.
- The headers of the sources are deleted, except the one that gave the IP, where only that IP is left.
- The `X-Forwarded-*` headers that Traefik manages are deleted, except those in `keepForwardedHeaders`. `Proto`, `Host` and `Port` are calculated again from the connection.
- Names that a backend may confuse with these ones, such as `X_Real_IP`, are deleted.

## Diagnostics

`X-Real-IP-Diagnostics` explains each decision:

| Value | Meaning |
|---|---|
| `source=akamai, ip=True-Client-IP, peer=198.51.100.20` | The connection came from the `akamai` source, and the IP from that header |
| `source=akamai, ip=connection, reason=no-valid-header, peer=198.51.100.20` | It came from `akamai`, but without a valid header |
| `source=akamai, ip=connection, reason=no-valid-header, action=rejected, peer=198.51.100.20` | The same, and `requireHeader: true` rejected it |
| `source=office, ip=connection, peer=203.0.113.50` | It came from a source without `headers` |
| `source=direct, ip=connection, peer=203.0.113.7` | It came from no source |
| `source=direct, ip=connection, action=rejected, peer=203.0.113.7` | The same, and `allowDirect: false` rejected it |

`peer` is always the address of the connection, which cannot be forged. With `rewriteRemoteAddr`, it is how the next middlewares and the backend can still
know which proxy it was.

To see it in the access log:

```yaml
accessLog:
  format: json
  fields:
    headers:
      names:
        X-Real-IP: keep
        X-Real-IP-Diagnostics: keep
```

```json
{
  "ClientAddr": "203.0.113.7:51234",
  "DownstreamStatus": 470,
  "request_X-Real-Ip": "203.0.113.7",
  "request_X-Real-Ip-Diagnostics": "source=direct, ip=connection, action=rejected, peer=203.0.113.7"
}
```

It is meant for people and logs, not for making decisions. New keys may be added, so look for the one you need and ignore the rest and their order.
Requests that match no router (404) never reach the plugin: in their log entries, this header is whatever the visitor sent.

## Checks before production

- [ ] The plugin is the first middleware of every public entrypoint, only once for each request, and backends are only reachable through Traefik.
- [ ] Entrypoints with `forwardedHeaders.insecure: true` always have the plugin. Without it, anyone can forge `X-Forwarded-*`.
- [ ] Entrypoints that should only receive CDN traffic have `allowDirect: false`.
- [ ] The entrypoint has `aliasHeadersStrategy: delete`. The plugin deletes the variants of its own headers, but not those of others, such as `X_Auth_User`. [Details](docs/client-ip.md#header-aliases).
- [ ] The CDN **overwrites** its header when the visitor sends it. In Akamai, disable *Allow Clients To Set True Client IP Header*.
- [ ] The connection to Traefik is made by the CDN itself. An HTTP load balancer in between hides which CDN it was.
- [ ] If anyone could point their own CDN account at your server, authenticate the CDN with mTLS or a secret header. Its ranges are shared by all its customers.

To test it, send forged headers straight to Traefik from your computer. The backend must receive your real address:

```bash
curl https://your-origin/ -H 'True-Client-IP: 1.1.1.1' -H 'CF-Connecting-IP: 1.1.1.1' -H 'X-Forwarded-For: 1.1.1.1'
```

With `allowDirect: false`, the answer must be the rejection code instead.

## Troubleshooting

Start with the [diagnostics header](#diagnostics) in the access log.

| Symptom | Diagnostics | Likely cause |
|---|---|---|
| The IP belongs to the CDN | `source=direct` | Its ranges are out of date |
| The IP belongs to the CDN | `reason=no-valid-header` | The CDN does not send the configured header. With `X-Forwarded-For` or `X-Real-IP`, Traefik deletes it because the entrypoint does not have `insecure: true`. See [Only X-Forwarded-For](#only-x-forwarded-for) |
| Visitors are rejected | `source=direct`, `action=rejected` | They do not come through the CDN, or its ranges are out of date |
| Visitors are rejected | `reason=no-valid-header, action=rejected` | The CDN does not send the configured header, and its source has `requireHeader` |
| The backend creates `http://` links, or redirects forever | Correct | TLS ends in the load balancer. Add `X-Forwarded-Proto` to its `keepForwardedHeaders` |
| Routers stopped working after a change | None | The configuration is not valid. The Traefik log has the reason |
| `rateLimit` or `ipAllowList` still use the CDN | Correct | `rewriteRemoteAddr` is not set |
| `rateLimit` counts all the visitors together, or `ipAllowList` rejects everyone | Correct | The middleware has `ipStrategy.depth` or `excludedIPs`, which read `X-Forwarded-For`. Remove them |
| `ClientHost` in the access log is not the client | Correct | It is calculated before the plugin runs. Use `request_X-Real-Ip` instead |

## Upgrading

### From v1.0.0-beta.5

- **The `X-Forwarded-*` headers of a source no longer reach the backend.** If TLS ends in your load balancer, add `X-Forwarded-Proto` to the
  `keepForwardedHeaders` of its source. Do the same with any other that your backend needs, but only if the proxy always overwrites it.
- **The backend only receives the source header that gave the IP.** If it read another one, such as `CF-Connecting-IP` on direct traffic, it must read `X-Real-IP`.
- **With `rewriteRemoteAddr`, middlewares no longer find `X-Forwarded-For`.** Remove `ipStrategy.depth` and `ipStrategy.excludedIPs` from `rateLimit`,
  `ipAllowList` and others: with them, every visitor looks the same. Without those options they use the client IP.
- **An option that does not exist is an error.** Before, Traefik ignored it. The routers that use the plugin stop being served, and the Traefik log names the option.
- **The most specific range selects the source**, instead of the first one. The same range in two sources is an error.

### From v1.0.0-beta.4 or earlier

`v1.0.0-beta.4` and earlier trusted every connection by default and read the address that the client can forge. That is gone: `sources` is the only
way to configure the plugin.

**Change the configuration and the version together.** With the old options the plugin does not start, and the routers that use it stop being served.

**Create one source for each CDN, with only the header that this CDN sets.** If you copy an old list with several CDNs into one source, a visitor
who comes through one of them can send the header of the other. [Why](docs/client-ip.md#why-each-header-needs-its-own-ranges).

| Before | Now |
|---|---|
| `trustedIPs` | `trustedIPs` of each source |
| `processHeaders` | `headers` of each source, with only the names that its proxies set. Remove `clientAddress`: the address of the connection is always the last resort |
| `trustAll: true` | List your proxies. Do not use `0.0.0.0/0`: every address counts as a proxy, so the leftmost one is used, and any visitor can write it |
| `strategy`, `depth` | Nothing. Headers are always read from the right, skipping `trustedIPs`. If you used `depth` to skip proxies, add their ranges |
| `headerName` | `clientIPHeader` |
| `trustedHeader` | `diagnosticsHeader`, for logs only. It says which source it was instead of `yes` or `no` |
| `forceOverwrite` | Nothing. The header is always written |

The plugin does not start while an old option is left, and the error names it. After removing `trustedHeader`, check your backends: visitors can send that header,
and **nobody overwrites it any more**. They must stop reading that header. If one still does, remove the header with the `headers` middleware of Traefik.

```yaml
# Before
trustAll: false
trustedIPs:
  - "198.51.100.0/24"
processHeaders:
  - headerName: True-Client-IP
    depth: 0
  - headerName: clientAddress
```

```yaml
# Now
sources:
  - name: akamai
    trustedIPs:
      - "198.51.100.0/24"
    headers:
      - True-Client-IP
```

## Development

```bash
go test .                      # unit tests
pwsh ./Test-Integration.ps1    # integration tests: starts Traefik with Docker Compose
```

Contributions are welcome. [docker-compose.yml](docker-compose.yml) has working examples.

## License

Apache License 2.0. See [LICENSE](LICENSE).
