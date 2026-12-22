# Client IP addresses behind a proxy: resolve once, trust everywhere

This guide explains why "what is the client's IP?" is hard behind a CDN, and how to answer it **in a single place**
so that nothing downstream has to answer it again.

- [The problem](#the-problem)
- [The idea: a single point of resolution](#the-idea-a-single-point-of-resolution)
- [Where each value comes from](#where-each-value-comes-from)
- [Why the leftmost IP is wrong](#why-the-leftmost-ip-is-wrong)
- [Recommended setup](#recommended-setup)
- [Configuring the consumers](#configuring-the-consumers)
- [What `rewriteRemoteAddr` changes](#what-rewriteremoteaddr-changes)
- [What this plugin cannot fix](#what-this-plugin-cannot-fix)
- [Checklist](#checklist)

The examples use Akamai. Any other CDN or load balancer works the same way with its own ranges and header.

## The problem

```
client 203.0.113.7  ──►  CDN 198.51.100.20  ──►  Traefik  ──►  geoblock, CrowdSec, rateLimit, WAF, app, logs
```

The only address Traefik knows for certain is the one at the other end of the TCP connection, and that is the CDN.
The client's address only arrives as text in a header, and anyone can write a header.

So every component that needs the client IP has to answer the same two questions: *which header do I read?* and
*which proxies do I believe?* Each one does it with its own option:

| Component | Header option | Trusted proxies option |
|---|---|---|
| Traefik entrypoint | fixed (`X-Forwarded-*`, `X-Real-Ip`) | `forwardedHeaders.trustedIPs` |
| `rateLimit`, `inFlightReq`, `ipAllowList` | fixed (`X-Forwarded-For`) | `ipStrategy.excludedIPs` or `depth`, on **each** middleware |
| traefik-geoblock | `ipHeaders` | `trustedProxies` |
| CrowdSec bouncer | `ForwardedHeadersCustomName` | `ForwardedHeadersTrustedIPs` |
| ModSecurity CRS (nginx) | `REAL_IP_HEADER` | `SET_REAL_IP_FROM` |
| Application | depends on the framework | depends on the framework |

The CDN's ranges end up copied in many places. When they change, one copy is forgotten, and two components disagree
about who the client is: the WAF blocks one address while the rate limiter counts another.

## The idea: a single point of resolution

This plugin answers the two questions **once**, as early as possible, and publishes the result:

```
                    ┌──────────────── Traefik ────────────────────────────────┐
client ──► CDN ──►  │ entrypoint ──► realip ──► geoblock, CrowdSec, rateLimit │ ──► WAF ──► app
                    │                  │                                      │
                    └──────────────────┼──────────────────────────────────────┘
                                       └─ X-Real-Ip   (always overwritten)
                                          RemoteAddr  (optional)
```

Everything after it reads `X-Real-Ip` and believes it. That is safe because of three conditions, and all three are needed:

1. The plugin **always overwrites** the header (`forceOverwrite: true`, the default), so a value sent by the client never survives.
2. Headers are only read when the connection comes from a known proxy (`trustAll: false` and `trustedIPs`).
   For any other connection, the client is the address of the connection itself.
3. There is **no way around the plugin**: it is on the entrypoint, and the backends are only reachable through Traefik.

## Where each value comes from

| Value | Who writes it | Can the client forge it? |
|---|---|---|
| `req.RemoteAddr` | The TCP connection | No, but behind a CDN it is the CDN |
| `X-Forwarded-For` | Each proxy adds the address it received the connection from, at the right end | The left part, yes |
| `True-Client-IP` | Akamai, if the property enables it | Yes, if the property does not enable it or lets clients set it |
| `X-Real-Ip` on arrival | Anyone. Traefik fills it with the peer address when it is missing | Yes, through a trusted proxy that forwards it |
| `X-Real-Ip` after this plugin | This plugin | No, with the setup below |

## Why the leftmost IP is wrong

It is often said that the first address of `X-Forwarded-For` is the original client. That is only true if the client is honest.
Proxies **append** to what the request already had, so a client that sends `X-Forwarded-For: 1.1.1.1` produces:

```
X-Forwarded-For: 1.1.1.1, 203.0.113.7, 198.51.100.20
                 ───┬───  ─────┬─────  ──────┬──────
                 invented   real client   CDN server
                 by client  (seen by CDN) (seen by the next CDN server)
```

- `depth: -1` (leftmost) returns `1.1.1.1`: **the client chooses its own IP**. It can get past a geoblock or a rate limit, or get someone else banned.
- A fixed depth (`depth: 1`) is right here, but fails as soon as the CDN uses one server more or less.
- `strategy: RightmostUntrusted` starts at the right, skips the addresses in `trustedIPs`, and stops at the first one that is not there:
  `203.0.113.7`. Whatever the client writes stays to the left and is never reached.

Special cases of `RightmostUntrusted`:

| Case | Result |
|---|---|
| Several `X-Forwarded-For` lines | Read as one list, in order |
| Every address is trusted (a health check of the CDN itself) | The leftmost one, where the request started |
| The walk reaches something that is not an IP address | The header is discarded and the next entry of `processHeaders` is used. It never keeps reading to the left |

## Recommended setup

Static configuration. `aliasHeadersStrategy` needs Traefik v3.7.12 or later:

```yaml
entryPoints:
  websecure:
    address: ":443"
    forwardedHeaders:
      trustedIPs:                      # without this, Traefik deletes X-Forwarded-* before the plugin runs
        - "198.51.100.0/24"            # EXAMPLE. Use the ranges published by your CDN
        - "2001:db8:ed9e::/48"
    http:
      aliasHeadersStrategy: delete     # see "Header aliases" below
      middlewares:
        - realip@file                  # first in the list

accessLog:
  format: json
  fields:
    headers:
      names:
        X-Real-Ip: keep
```

Dynamic configuration (`file` provider):

```yaml
http:
  middlewares:
    realip:
      plugin:
        realip:
          headerName: X-Real-Ip
          forceOverwrite: true
          trustAll: false              # the default is true: set it explicitly
          trustedIPs:
            - "198.51.100.0/24"        # same list as the entrypoint
            - "2001:db8:ed9e::/48"
          rewriteRemoteAddr: true
          processHeaders:
            - headerName: True-Client-IP     # only if the property sends it, see below
              depth: 0
            - headerName: X-Forwarded-For
              strategy: RightmostUntrusted
            - headerName: clientAddress      # always last: the address of the connection
```

| Request | `X-Real-Ip` |
|---|---|
| From the CDN, with `True-Client-IP` | That value |
| From the CDN, without it | First untrusted address of `X-Forwarded-For`, from the right |
| Not from the CDN, whatever headers it brings | The address of the connection |

The list of ranges is still needed in **two** places, the entrypoint and this plugin, because Traefik cleans
`X-Forwarded-*` before any middleware runs. It is no longer needed anywhere else. Do not replace the entrypoint list
with `forwardedHeaders.insecure: true`: it would also let anyone forge `X-Forwarded-Proto` and `X-Forwarded-Host`.

### Kubernetes: ranges in a ConfigMap

Since Traefik v3.8.0, a `Middleware` resource can
[take a value from a ConfigMap](https://doc.traefik.io/traefik/reference/routing-configuration/kubernetes/crd/http/middleware/#referencing-a-secret-or-a-configmap-in-a-plugin-configuration)
in its own namespace. Changes are applied without restarting Traefik, so the ranges can be updated by a scheduled job:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: cdn-ranges
  namespace: traefik
data:
  cidrs: |
    # EXAMPLE. Use the ranges published by your CDN
    198.51.100.0/24
    2001:db8:ed9e::/48
---
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: realip
  namespace: traefik
spec:
  plugin:
    realip:
      trustAll: false
      trustedIPs: urn:k8s:configmap:cdn-ranges:cidrs
      rewriteRemoteAddr: true
      processHeaders:
        - headerName: True-Client-IP
          depth: 0
        - headerName: X-Forwarded-For
          strategy: RightmostUntrusted
        - headerName: clientAddress
```

- **Format.** CIDRs separated by line breaks, spaces or commas, with `#` comments. A CIDR written after a comma inside a
  comment (`# old, 10.0.0.0/8`) is an error, because Traefik splits the text on commas before the plugin sees it.
- **A bad update takes the entrypoint down.** If the ConfigMap or the key is missing, or a CIDR is invalid, the middleware cannot be
  built and every router that uses it stops being served. Validate the list before writing it.
- **The entrypoint list cannot use this.** `forwardedHeaders.trustedIPs` is static configuration: changing it needs a restart.
  Traefik does not touch `True-Client-IP`, so if the CDN always sends it, the client IP only depends on the ConfigMap. The entrypoint list is
  still needed for `X-Forwarded-For` (the fallback), `X-Forwarded-Proto` and `X-Forwarded-Host`.

### Akamai

- **Ranges.** Akamai publishes its list through [Origin IP ACL](https://techdocs.akamai.com/origin-ip-acl/docs/welcome). It changes, so plan how to update it.
- **`True-Client-IP`.** List it only if the property has *Send True Client IP Header* enabled and
  *Allow Clients To Set True Client IP Header* disabled. According to the
  [documentation](https://techdocs.akamai.com/property-mgr/reference/latest-origin), if clients are allowed to set it, the edge server passes
  their value to the origin. If you are not sure, leave the header out: `X-Forwarded-For` with `RightmostUntrusted` is enough.
- **Shared ranges.** Edge servers are shared by all the CDN's customers. An address in the list proves that the request came
  through Akamai, not that it came through *your* property. If that matters, also authenticate the origin connection
  (mTLS, or a secret header added by the property).

### Header aliases

PHP and other CGI-style backends turn both `X-Real-Ip` and `X_Real_Ip` into `HTTP_X_REAL_IP`. For Go they are different headers, so the plugin
overwrites the first and the second would reach the backend with the client's value. `aliasHeadersStrategy: delete` removes
every header whose name contains anything other than letters, digits and dashes. This includes legitimate ones such as `X_Request_Id`:
check whether you use any. See [Headers with Aliasing Names](https://doc.traefik.io/traefik/security/header-aliases/).

## Configuring the consumers

They read `X-Real-Ip` and do not need the CDN's ranges:

| Consumer | Configuration |
|---|---|
| traefik-geoblock | `ipHeaders: [x-real-ip]` |
| CrowdSec bouncer | `ForwardedHeadersCustomName: X-Real-Ip`, with `ForwardedHeadersTrustedIPs` empty |
| ModSecurity CRS (nginx) | `REAL_IP_HEADER: X-Real-Ip`, and `SET_REAL_IP_FROM` with **Traefik's** address or network (the default, `127.0.0.1`, does not include it when it runs in another container) |
| `ipAllowList`, `rateLimit` | Nothing, with `rewriteRemoteAddr: true` |
| `inFlightReq` | `sourceCriterion.ipStrategy.depth: 0`, with `rewriteRemoteAddr: true` |
| Application | Read `X-Real-Ip`, **not** `X-Forwarded-For` |

`inFlightReq` groups by **host** by default, not by IP. Without a `sourceCriterion`, all the visitors of a site share the same limit:

```yaml
http:
  middlewares:
    per-client:
      inFlightReq:
        amount: 10
        sourceCriterion:
          ipStrategy:
            depth: 0      # 0 = req.RemoteAddr. An empty "ipStrategy: {}" is an error in the file provider
```

The plugin does not modify `X-Forwarded-For`, so the backend still receives the part written by the client.

## What `rewriteRemoteAddr` changes

`req.RemoteAddr` is a field of the request that all the middlewares share. Changing it affects everything that runs afterwards,
which is why Traefik's native middlewares work without an `ipStrategy`.

- The port becomes `0` (`203.0.113.7:0`), because the client's real port is not known. If the client is connected directly, nothing changes.
- It requires `trustAll: false`. Otherwise any client could choose the address that `ipAllowList` checks, so the plugin refuses to start.
- Middlewares that use `ipStrategy.depth` (greater than 0) or `excludedIPs` keep reading `X-Forwarded-For`. Remove those options.
- Traefik adds `RemoteAddr` to the `X-Forwarded-For` it sends to the backend. With the rewrite, it adds the client instead of the CDN:
  `1.1.1.1, 203.0.113.7` becomes `1.1.1.1, 203.0.113.7, 203.0.113.7`. A backend that counts positions from the right needs a review.
- After the rewrite, no later component can know which CDN server made the connection. In the access log it is still in `ClientAddr`.

## What this plugin cannot fix

Entrypoint middlewares run **after** the router has been chosen, not before. These parts of Traefik do not see the resolved IP:

- **The `ClientIP()` matcher** in router rules compares against the address of the connection (the CDN). Use `ipAllowList` instead.
- **Requests that match no router** (404) do not go through any middleware. In their log entries, `request_X-Real-Ip` is the value
  Traefik set (usually the CDN), not the client.
- **`ClientHost` in the access log** is calculated before the middlewares, and contains the whole `X-Forwarded-For`, forged part included.
  Use `request_X-Real-Ip`:

  ```json
  {
    "ClientAddr": "198.51.100.20:48820",
    "ClientHost": "1.1.1.1, 203.0.113.7",
    "request_X-Real-Ip": "203.0.113.7"
  }
  ```

## Checklist

- [ ] The plugin is the first middleware of every public entrypoint.
- [ ] `trustAll: false`, and `trustedIPs` contains only proxies you control or use. Avoid whole private ranges if clients can connect from them.
- [ ] `forwardedHeaders.trustedIPs` has the same list.
- [ ] `clientAddress` is the last entry of `processHeaders`. Without it, connections that do not come from a proxy get an empty header.
- [ ] `aliasHeadersStrategy: delete` on the entrypoint.
- [ ] Backends are not reachable without going through Traefik.
- [ ] No downstream component reads `X-Forwarded-For` or has its own list of CDN ranges.

Quick test, from a machine that is not the CDN, straight to Traefik. The backend must receive your real address:

```bash
curl https://your-origin/ -H 'True-Client-IP: 1.1.1.1' -H 'X-Forwarded-For: 1.1.1.1' -H 'X-Real-Ip: 1.1.1.1'
```

Then repeat it through the CDN. The result must be the same.
