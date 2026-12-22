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

> [!WARNING]
> The defaults (`trustAll: true`, leftmost IP) **let the client choose its own IP**. They are kept for compatibility.
> Always set `trustAll: false`, as in the examples below.

## Contents

- [Install](#install)
- [Choose your setup](#choose-your-setup)
- [Options](#options)
- [How the IP is chosen](#how-the-ip-is-chosen)
- [Checks before production](#checks-before-production)
- [Troubleshooting](#troubleshooting)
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

`sources` ties each header to the proxies that are allowed to send it. It needs a version later than `v1.0.0-beta.4`.

```yaml
http:
  middlewares:
    realip:
      plugin:
        realip:
          trustAll: false
          rewriteRemoteAddr: true
          sources:
            - name: akamai
              trustedIPs:
                - "198.51.100.0/24"
              processHeaders:
                - headerName: True-Client-IP
            - name: cloudflare
              trustedIPs:
                - "192.0.2.0/24"
              processHeaders:
                - headerName: CF-Connecting-IP
```

| The connection comes from | Client IP |
|---|---|
| The Akamai ranges | `True-Client-IP`. Any other header is ignored |
| The Cloudflare ranges | `CF-Connecting-IP`. Any other header is ignored |
| Anywhere else | The address of the connection. Every header is ignored |

Traefik does not touch those two headers, so the entrypoint needs no `forwardedHeaders` settings and the ranges live only here.
The CDN must connect to Traefik over HTTPS: without those settings, Traefik also ignores the `X-Forwarded-Proto` and `X-Forwarded-Host` of the CDN.
See [what this setup requires](docs/client-ip.md#recommended-setup).

### Only X-Forwarded-For

Traefik deletes `X-Forwarded-For` unless the entrypoint trusts the proxy, so the ranges are needed in two places:

```yaml
# Static configuration
entryPoints:
  websecure:
    address: ":443"
    forwardedHeaders:
      trustedIPs:
        - "198.51.100.0/24"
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
          trustAll: false
          rewriteRemoteAddr: true
          sources:
            - name: load-balancer
              trustedIPs:
                - "198.51.100.0/24"
              processHeaders:
                - headerName: X-Forwarded-For
                  strategy: RightmostUntrusted
```

## Options

| Option | Default | Description |
|---|---|---|
| `enabled` | `true` | `false` passes every request through unchanged |
| `headerName` | `X-Real-IP` | Header where the client IP is written |
| `trustAll` | `true` | `true` believes the headers of any connection. **Set it to `false`** |
| `sources` | none | List of [sources](#sources). Requires `trustAll: false`, and replaces `trustedIPs` and `processHeaders` |
| `rewriteRemoteAddr` | `false` | Also write the client IP in `RemoteAddr`, so that `rateLimit`, `ipAllowList` and other middlewares use it. Requires `trustAll: false`. [Details](docs/client-ip.md#what-rewriteremoteaddr-changes) |
| `forceOverwrite` | `true` | Write `headerName` even when no IP is found, so that a value sent by the client never survives |
| `trustedHeader` | none | Header that receives `yes` or `no`: whether the connection came from a trusted proxy |
| `trustedIPs` | none | Without `sources`: ranges of the trusted proxies. Required when `trustAll` is `false` |
| `processHeaders` | see below | Without `sources`: [headers](#headers) to read, in order |

### Sources

| Field | Description |
|---|---|
| `name` | Any text. It identifies the source in error messages |
| `trustedIPs` | Required. CIDR ranges of the proxies |
| `processHeaders` | Required. [Headers](#headers) to read when the connection comes from those ranges, in order |

`trustedIPs` is a list of CIDRs, or a block of text with one CIDR per line and `#` comments. That makes it possible to
[read each list from a Kubernetes ConfigMap](docs/client-ip.md#kubernetes-ranges-in-a-configmap).

If two sources contain the same address, the first one is used.

### Headers

| Field | Description |
|---|---|
| `headerName` | Header to read. `clientAddress` is a special name for the address of the connection |
| `strategy` | `Depth` (default): the address at a fixed position. `RightmostUntrusted`: from the right, the first address that is not in `trustedIPs` |
| `depth` | Position for `Depth`: `0` is the rightmost, `1` the second from the right, `-1` the leftmost. The default is `0` in `sources`. [Without `sources`](#without-sources), always write it |

With `X-Forwarded-For: 1.1.1.1, 203.0.113.7, 198.51.100.20`, where the client wrote the first address and the last one is a trusted proxy:

| Setting | Result |
|---|---|
| `strategy: RightmostUntrusted` | `203.0.113.7`, the client |
| `depth: 0` | `198.51.100.20`, the proxy |
| `depth: 1` | `203.0.113.7`, until the number of proxies changes |
| `depth: -1` | `1.1.1.1`, **forged** |

### Without sources

One list of proxies and one list of headers is enough when every proxy sends the same headers:

```yaml
http:
  middlewares:
    realip:
      plugin:
        realip:
          trustAll: false
          rewriteRemoteAddr: true
          trustedIPs:
            - "198.51.100.0/24"
          processHeaders:
            - headerName: X-Forwarded-For
              strategy: RightmostUntrusted
            - headerName: clientAddress
```

- **Always end `processHeaders` with `clientAddress`.** It is what direct traffic uses. Without it, direct traffic gets an empty header.
- **Always write `strategy` or `depth`.** An omitted `depth` is `-1`, the address that the client can forge, in the first four entries.
- **In older versions of Traefik (v3.5.0, for example), a short list keeps the last entries of the default one**, which is `X-Forwarded-For`,
  `X-Real-IP`, `CF-Connecting-IP`, `clientAddress`. Ending with `clientAddress` also avoids that, because later entries are never reached.

None of this applies to `sources`.

## How the IP is chosen

1. The plugin looks at the address of the connection, which cannot be forged.
2. If it belongs to a source, or to `trustedIPs`, the headers configured for it are read in order. The first one with an address wins.
3. If it does not, every header is ignored and the address of the connection is the client.
4. The result is written in `headerName` and, with `rewriteRemoteAddr`, in `RemoteAddr`.

With `sources`, a value that is not an IP address is skipped, and the address of the connection is used when no header is left. Without `sources`, that only happens if
`clientAddress` is in the list, and the `Depth` strategy copies the value without checking that it is an IP address.

## Checks before production

- [ ] The plugin is the first middleware of every public entrypoint, and backends are only reachable through Traefik.
- [ ] `trustAll` is `false`.
- [ ] The entrypoint has `aliasHeadersStrategy: delete`. Some backends read `X_Real_IP` as if it were `X-Real-IP`. [Details](docs/client-ip.md#header-aliases).
- [ ] The CDN **overwrites** its header when the visitor sends it. In Akamai, disable *Allow Clients To Set True Client IP Header*.
- [ ] The connection to Traefik is made by the CDN itself. An HTTP load balancer in between hides which CDN it was.
- [ ] If anyone could point their own CDN account at your server, authenticate the CDN with mTLS or a secret header. Its ranges are shared by all its customers.

To test it, send forged headers straight to Traefik from your computer. The backend must receive your real address:

```bash
curl https://your-origin/ -H 'True-Client-IP: 1.1.1.1' -H 'CF-Connecting-IP: 1.1.1.1' -H 'X-Forwarded-For: 1.1.1.1'
```

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| The IP belongs to the CDN | Its ranges are out of date, or the CDN does not send the configured header |
| The IP belongs to the CDN, and you use `X-Forwarded-For` | The entrypoint does not trust the proxy, so Traefik deletes the header. See [Only X-Forwarded-For](#only-x-forwarded-for) |
| The header is empty | Without `sources`, `clientAddress` is missing from `processHeaders` |
| Routers stopped working after a change | The configuration is not valid. The Traefik log has the reason |
| `rateLimit` or `ipAllowList` still use the CDN | `rewriteRemoteAddr` is not set, or the middleware has an `ipStrategy`. Remove it |
| The access log shows the wrong client | `ClientHost` is calculated before the plugin runs. Log `X-Real-IP` instead, as below |

```yaml
accessLog:
  format: json
  fields:
    headers:
      names:
        X-Real-IP: keep        # appears as request_X-Real-Ip
```

## Development

```bash
go test .                      # unit tests
pwsh ./Test-Integration.ps1    # integration tests: starts Traefik with Docker Compose
```

Contributions are welcome. [docker-compose.yml](docker-compose.yml) has working examples.

## License

Apache License 2.0. See [LICENSE](LICENSE).
