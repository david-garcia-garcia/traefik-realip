# Client IP addresses behind a proxy: resolve once, trust everywhere

This guide explains why "what is the client's IP?" is hard behind a CDN, and how to answer it **in a single place**
so that nothing downstream has to answer it again.

- [The problem](#the-problem)
- [The idea: a single point of resolution](#the-idea-a-single-point-of-resolution)
- [Where each value comes from](#where-each-value-comes-from)
- [Why the leftmost IP is wrong](#why-the-leftmost-ip-is-wrong)
- [Recommended setup](#recommended-setup)
- [Proxies that only send X-Forwarded-For](#proxies-that-only-send-x-forwarded-for)
- [Kubernetes: ranges in a ConfigMap](#kubernetes-ranges-in-a-configmap)
- [Notes for each CDN](#notes-for-each-cdn)
- [Header aliases](#header-aliases)
- [Configuring the consumers](#configuring-the-consumers)
- [What `rewriteRemoteAddr` changes](#what-rewriteremoteaddr-changes)
- [What this plugin cannot fix](#what-this-plugin-cannot-fix)
- [Checklist](#checklist)

The examples use Akamai and Cloudflare. Any other CDN or load balancer works the same way with its own ranges and header.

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

1. The plugin **always overwrites** the header, so a value sent by the client never survives.
2. A header is only read when the connection comes from a proxy that is allowed to send it (`sources`).
   For any other connection, the client is the address of the connection itself.
3. There is **no way around the plugin**: it is on the entrypoint, and the backends are only reachable through Traefik.

## Where each value comes from

| Value | Who writes it | Can the client forge it? |
|---|---|---|
| `req.RemoteAddr` | The TCP connection | No, but behind a CDN it is the CDN |
| `X-Forwarded-For` | Each proxy adds the address it received the connection from, at the right end | The left part, yes |
| `True-Client-IP` | Akamai, if the property enables it | Yes, if the property does not enable it or lets clients set it, or if the request comes through another CDN |
| `CF-Connecting-IP` | Cloudflare | Yes, if the request comes through another CDN |
| `X-Real-Ip` on arrival | Anyone. Traefik fills it with the peer address when it is missing, so the plugin ignores that value | Yes, unless the proxy overwrites it |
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

- The leftmost address is `1.1.1.1`: **the client chooses its own IP**. It can get past a geoblock or a rate limit, or get someone else banned.
- A fixed position (the second from the right) is correct here, but fails as soon as the CDN uses one server more or less.
- This plugin starts at the right, skips the addresses in the `trustedIPs` of the source, and stops at the first one that is not there:
  `203.0.113.7`. Whatever the client writes stays to the left and is never reached.

Special cases:

| Case | Result |
|---|---|
| Several `X-Forwarded-For` lines | Read as one list, in order |
| Every address is trusted (a health check of the CDN itself) | The leftmost one, where the request started |
| The walk reaches something that is not an IP address | The header is discarded and the next one of the source is used, or the address of the connection. It never keeps reading to the left |
| The visitor's own address is in the `trustedIPs` of the source | It looks like one more proxy, so the address on its left is used, and the visitor may have written it. Only list proxies in `trustedIPs`, not networks with visitors. In a CDN, see [Cloudflare](#cloudflare) |

## Recommended setup

This setup is for CDNs that send the client IP in a header of their own, such as `True-Client-IP` or `CF-Connecting-IP`.
Direct traffic can use the same entrypoint. If your proxy only sends `X-Forwarded-For`, see the [next section](#proxies-that-only-send-x-forwarded-for).

Static configuration. `aliasHeadersStrategy` needs Traefik v3.7.12 or later:

```yaml
entryPoints:
  websecure:
    address: ":443"
    # no forwardedHeaders: Traefik deletes X-Forwarded-* from everyone, and leaves the CDN headers alone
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
        X-Real-Ip-Diagnostics: keep    # how the plugin chose the IP
```

Dynamic configuration (`file` provider):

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
                - "198.51.100.0/24"    # EXAMPLE. Use the ranges published by your CDN
                - "2001:db8:ed9e::/48"
              headers:
                - True-Client-IP
            - name: cloudflare
              trustedIPs:
                - "192.0.2.0/24"       # EXAMPLE
              headers:
                - CF-Connecting-IP
```

| Request | `X-Real-Ip` |
|---|---|
| From Akamai | `True-Client-IP` |
| From Cloudflare | `CF-Connecting-IP` |
| From one of them, without its header or with something that is not an IP address | The address of the connection. With `requireHeader: true` in its source, the request is rejected |
| From anywhere else, whatever headers it brings | The address of the connection. With `allowDirect: false`, the request is rejected |

What you get:

- **The ranges are in one place**, and changing them does not need a restart.
- **The backend receives a clean `X-Forwarded-For`**, with only the client IP. Traefik deletes the one that arrives, and then adds
  `RemoteAddr`, which `rewriteRemoteAddr` has already corrected.

What it requires:

- The CDN connects to Traefik over HTTPS. Traefik calculates `X-Forwarded-Proto` from that connection.
- You do not need any other `X-Forwarded-*` header sent by the CDN. If you do, see [`keepForwardedHeaders`](#load-balancers-that-end-tls).
- The connection arrives from the CDN itself. If an HTTP load balancer sits in between, every connection has its address and the sources
  cannot be told apart. A TCP load balancer is fine if it keeps the client address or uses the PROXY protocol.

### Why each header needs its own ranges

With one list for both CDNs, a visitor who comes through Cloudflare can send `True-Client-IP: 1.1.1.1`. The connection is trusted, the
header is there, and the visitor has chosen an IP. `sources` never reads the header of one CDN on a connection from another.

Chaining one instance of the plugin for each CDN does not solve it. The second instance sees the client resolved by the first,
and if that address belongs to the other CDN, it believes the forged header.

## Proxies that only send X-Forwarded-For

For example, Akamai when the property does not send `True-Client-IP`. The header can be used, but **only from the right**: the proxy adds
the address it saw at the end, and everything before it was written by someone else.

Traefik deletes `X-Forwarded-For` before the plugin runs unless the entrypoint trusts the connection. `insecure: true` lets it through, and the plugin
decides who to believe, so the ranges stay in one place:

```yaml
# Static configuration
entryPoints:
  akamai:
    address: ":8443"
    forwardedHeaders:
      insecure: true                   # only safe with realip as the first middleware
    http:
      aliasHeadersStrategy: delete
      middlewares:
        - realip-xff@file
```

```yaml
# Dynamic configuration
http:
  middlewares:
    realip-xff:
      plugin:
        realip:
          rewriteRemoteAddr: true
          sources:
            - name: akamai
              trustedIPs:
                - "198.51.100.0/24"
              headers:
                - X-Forwarded-For
```

- **Do not list `True-Client-IP` here.** If the property does not manage it, the visitor can send it.
- **Do not mix it with properties that do send `True-Client-IP`.** They share the same ranges, so the plugin cannot tell them apart. Use another
  entrypoint, or read `X-Forwarded-For` for all of them.
- **Reject direct traffic** with `allowDirect: false` if this entrypoint only receives requests from the CDN.
- **The list must cover every server the proxy adds to the header.** If `X-Real-Ip` shows addresses of the CDN, ranges are missing.
- The backend receives `X-Forwarded-For` with the client IP, without the part written by the visitor.
- **`X-Real-IP` works the same way**: list it in `headers` if the load balancer sends it. Traefik also deletes it without `insecure`.
  When it is missing, Traefik writes the address of the connection in it, with `insecure` too. The plugin treats that value as a missing header.
- **`requireHeader: true` also rejects the health checks of the load balancer** if they arrive without the header, or with its own address in `X-Real-IP`.
  Send them to another entrypoint, or leave `requireHeader` off.

If you can, ask for the CDN to send its own header. Then the entrypoint does not need `insecure`.

### Load balancers that end TLS

If the load balancer receives HTTPS and connects to Traefik over HTTP, only its `X-Forwarded-Proto` says that the visitor used HTTPS. Keep it:

```yaml
          sources:
            - name: load-balancer
              trustedIPs:
                - "198.51.100.0/24"
              headers:
                - X-Forwarded-For
              keepForwardedHeaders:
                - X-Forwarded-Proto
```

List only the headers that the load balancer **always overwrites**. Any other is a header that the visitor can write, and your backend will believe it.
The entrypoint needs `insecure: true`, or Traefik deletes them first.

### What `insecure` leaves uncovered

The plugin does what Traefik would do without `insecure`: it deletes the `X-Forwarded-*` headers that Traefik
manages, `X-Forwarded-Tls-Client-Cert` included, and calculates `X-Forwarded-Proto`, `X-Forwarded-Host` and `X-Forwarded-Port` from the connection.

These parts of Traefik run before the plugin, so they still see forged values. They do not reach the backend:

- Router rules that read an `X-Forwarded-*` header. `Host()` is not affected, because it uses the real host.
- Traces, `ClientHost` in the access log, and requests that match no router (404).

And there are some conditions:

- **The plugin is on the entrypoint, and first.** Any router that skips it receives forged headers. If another middleware runs before, the headers
  it adds are deleted too, such as the `X-Forwarded-Prefix` of `stripPrefix`.
- **Every proxy whose `X-Forwarded-*` headers you need is in a source that keeps them.** This includes internal load balancers.

`forwardedHeaders.trustedIPs` with the ranges of the proxy also works, and covers the first list. In exchange, the ranges are in two places, and changing them
needs a restart.

## Kubernetes: ranges in a ConfigMap

Since Traefik v3.8.0, a `Middleware` resource can
[take a value from a ConfigMap](https://doc.traefik.io/traefik/reference/routing-configuration/kubernetes/crd/http/middleware/#referencing-a-secret-or-a-configmap-in-a-plugin-configuration)
in its own namespace. Each source can have its own, and changes are applied without restarting Traefik, so a scheduled job can update the ranges:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: akamai-ranges
  namespace: traefik
data:
  cidrs: |
    # EXAMPLE. Use the ranges published by your CDN
    198.51.100.0/24
    2001:db8:ed9e::/48
---
apiVersion: v1
kind: ConfigMap
metadata:
  name: cloudflare-ranges
  namespace: traefik
data:
  cidrs: |
    # EXAMPLE
    192.0.2.0/24
---
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: realip
  namespace: traefik
spec:
  plugin:
    realip:
      rewriteRemoteAddr: true
      sources:
        - name: akamai
          trustedIPs: urn:k8s:configmap:akamai-ranges:cidrs
          headers:
            - True-Client-IP
        - name: cloudflare
          trustedIPs: urn:k8s:configmap:cloudflare-ranges:cidrs
          headers:
            - CF-Connecting-IP
```

- **Name.** On the entrypoint, this `Middleware` is `traefik-realip@kubernetescrd`: namespace, name and provider.
- **Updates.** Traefik watches the ConfigMaps. When the text changes, it builds all the routers and middlewares again, `realip` included, and then starts using them, without a restart.
  Writing the same text again does nothing. Traefik needs permission to `get`, `list` and `watch` `configmaps`.
- **Format.** CIDRs or single addresses, separated by line breaks, spaces or commas, with `#` comments. An address written after a comma inside a
  comment (`# old, 10.0.0.0/8`) is an error, because Traefik splits the text on commas before the plugin sees it.
- **A bad update takes the entrypoint down.** If a ConfigMap or a key is missing, a list is empty, or a CIDR is invalid, the middleware cannot be
  built. Every router that uses it stops being served, direct traffic included. Traefik does not keep the last valid list, so validate the new one before writing it.

## Notes for each CDN

In every CDN, the servers are shared by all its customers. An address in the list proves that the request came through the CDN,
not that it came through *your* account. If that matters, also authenticate the connection (mTLS, or a secret header added by the CDN).

### Akamai

- **Ranges.** Akamai publishes its list through [Origin IP ACL](https://techdocs.akamai.com/origin-ip-acl/docs/welcome). It changes, so plan how to update it.
- **`True-Client-IP`.** Use it only if the property has *Send True Client IP Header* enabled and
  *Allow Clients To Set True Client IP Header* disabled. According to the
  [documentation](https://techdocs.akamai.com/property-mgr/reference/latest-origin), if clients are allowed to set it, the edge server passes
  their value to the origin. If you are not sure, use [`X-Forwarded-For`](#proxies-that-only-send-x-forwarded-for).

### CloudFront

- **`CloudFront-Viewer-Address`** has the address and the port of the visitor. The plugin removes the port, also from the header that the backend receives. CloudFront only sends it if an
  [origin request policy](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/adding-cloudfront-headers.html) adds it.

### Cloudflare

- **Use `CF-Connecting-IP`, not `X-Forwarded-For`.** Requests from a Worker have the address `2a06:98c0:3600::103`, which is inside the published ranges. In
  `X-Forwarded-For`, the plugin would skip it as one more proxy, and use what is on its left. `CF-Connecting-IP` has a single address.
- **Ranges.** Cloudflare publishes them at [cloudflare.com/ips](https://www.cloudflare.com/ips/).
- **`CF-Connecting-IP`.** A Cloudflare Worker can set this header on requests to servers that are not behind Cloudflare's proxy, according to the
  [documentation](https://developers.cloudflare.com/fundamentals/reference/http-headers/). Those requests also come from Cloudflare, so
  authenticate the connection if you use the address for access control.

## Header aliases

PHP and other CGI-style backends turn both `X-Real-Ip` and `X_Real_Ip` into `HTTP_X_REAL_IP`. For Go they are different headers. The plugin deletes the variants of the headers that it writes or cleans, but it does not
know the others that your backend believes, such as `X_Auth_User`. `aliasHeadersStrategy: delete` removes
every header whose name contains anything other than letters, digits and dashes. This includes legitimate ones such as `X_Request_Id`:
check whether you use any. See [Headers with Aliasing Names](https://doc.traefik.io/traefik/security/header-aliases/).

## Configuring the consumers

They read `X-Real-Ip` and do not need the CDN's ranges:

| Consumer | Configuration |
|---|---|
| traefik-geoblock | `ipHeaders: [x-real-ip]` |
| CrowdSec bouncer | `ForwardedHeadersCustomName: X-Real-Ip`, also with `rewriteRemoteAddr`, because the default is `X-Forwarded-For`. Leave `ForwardedHeadersTrustedIPs` empty: the header is then read on every request, which is safe only after this plugin |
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

With `X-Forwarded-For` in `keepForwardedHeaders`, the backend receives the whole chain, including the part written by the client.
With `rewriteRemoteAddr` too, the client is repeated at the end, because Traefik adds `RemoteAddr`: `1.1.1.1, 203.0.113.7` becomes
`1.1.1.1, 203.0.113.7, 203.0.113.7`. A backend that counts positions from the right needs a review.

## What `rewriteRemoteAddr` changes

`req.RemoteAddr` is a field of the request that all the middlewares share. Changing it affects everything that runs afterwards,
which is why Traefik's native middlewares work without an `ipStrategy`.

It is optional. Without it, `RemoteAddr` is still the proxy, and each consumer has to read the header of `clientIPHeader`:

- `rateLimit` and `inFlightReq` can, with `sourceCriterion.requestHeaderName`.
- `ipAllowList` cannot. It only reads `RemoteAddr` or `X-Forwarded-For`, so it needs the rewrite to avoid repeating the ranges in `ipStrategy`.

With the rewrite:

- The port becomes `0` (`203.0.113.7:0`), because the client's real port is not known. If the client is connected directly, nothing changes.
- Middlewares that use `ipStrategy.depth` (greater than 0) or `excludedIPs` read `X-Forwarded-For`, which the plugin deletes. They find no address, so remove those options.
- With `forwardedHeaders.notAppendXForwardedFor`, Traefik does not add the client to `X-Forwarded-For`, so the backend does not receive that header.
- A second instance of the plugin on a router would see the client as direct traffic. Use only one for each request.
- Traefik adds `RemoteAddr` to the `X-Forwarded-For` it sends to the backend. With the rewrite, the backend receives
  only the client. Without it, the backend receives `client, proxy`.
- After the rewrite, `RemoteAddr` no longer says which CDN server made the connection. It is in the `peer` of the diagnostics header, and in `ClientAddr` in the access log.

## What this plugin cannot fix

Entrypoint middlewares run **after** the router has been chosen, not before. These parts of Traefik do not see the resolved IP:

- **The `ClientIP()` matcher** in router rules compares against the address of the connection (the CDN). Use `ipAllowList` instead.
- **Requests that match no router** (404) do not go through any middleware, so `allowDirect: false` does not reject them. In their log entries,
  `request_X-Real-Ip` is the value Traefik set (usually the CDN), not the client, and `request_X-Real-Ip-Diagnostics` is whatever the visitor sent.
- **`ClientHost` in the access log** is calculated before the middlewares, and contains the whole `X-Forwarded-For`, forged part included, or the
  address of the CDN when Traefik deletes that header.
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
- [ ] Each source contains only proxies you control or use. Avoid whole private ranges if clients can connect from them.
- [ ] The entrypoint has no `forwardedHeaders`, or `insecure: true` if you need `X-Forwarded-For`, and then no router can skip the plugin.
- [ ] `allowDirect: false` on the entrypoints that should only receive CDN traffic.
- [ ] `aliasHeadersStrategy: delete` on the entrypoint.
- [ ] Backends are not reachable without going through Traefik.
- [ ] `keepForwardedHeaders` only has headers that the proxy always overwrites.
- [ ] No downstream component reads `X-Forwarded-For` or has its own list of CDN ranges.

Quick test, from a machine that is not the CDN, straight to Traefik. The backend must receive your real address:

```bash
curl https://your-origin/ -H 'True-Client-IP: 1.1.1.1' -H 'CF-Connecting-IP: 1.1.1.1' -H 'X-Forwarded-For: 1.1.1.1' -H 'X-Real-Ip: 1.1.1.1'
```

With `allowDirect: false`, the answer must be the rejection code instead.

Then repeat it through the CDN. The backend must receive your real address.
