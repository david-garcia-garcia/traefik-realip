# Client IP by source

## Purpose

Decide the client IP when direct traffic and proxies share an entrypoint, and explain the decision.

## Requirements

### Requirement: The connection selects the source
The plugin SHALL read only the headers of the source whose `trustedIPs` contain the address of the connection. When several do, it SHALL use the one with the most specific range.

#### Scenario: Header of another source
- **WHEN** a request arrives from a Cloudflare address with `CF-Connecting-IP: 203.0.113.7` and `True-Client-IP: 1.1.1.1`
- **THEN** the client IP is `203.0.113.7`

#### Scenario: Visitor with an address of another source
- **WHEN** a request arrives from an Akamai address, and `True-Client-IP` is an address of Cloudflare
- **THEN** the client IP is that address, and `CF-Connecting-IP` is not read

#### Scenario: Overlapping ranges
- **WHEN** the first source has `10.0.0.0/8`, the second one has `10.0.5.0/24`, and a request arrives from `10.0.5.1`
- **THEN** the second source is used

### Requirement: Other connections are direct traffic
The plugin SHALL use the address of the connection as the client IP when no source contains it, or when the selected source gives no valid IP address. When `allowDirect` is `false`, it SHALL reject with `rejectStatusCode` the connections that no source contains. It SHALL also reject the requests without a valid header of a source with `requireHeader`.

#### Scenario: Direct request with forged headers
- **WHEN** a request arrives from `203.0.113.7`, which is in no source, with `True-Client-IP: 1.1.1.1`
- **THEN** the client IP is `203.0.113.7`

#### Scenario: Header that is not an address
- **WHEN** the only header of the selected source contains `garbage`
- **THEN** the client IP is the address of the connection

#### Scenario: Direct request where only the CDN is accepted
- **WHEN** `allowDirect` is `false`, `rejectStatusCode` is `470`, and a request arrives from an address in no source
- **THEN** the response status is `470` and the request does not reach the next handler

#### Scenario: Source that requires its header
- **WHEN** a source has `requireHeader: true` and sends a request without a valid header
- **THEN** the response status is `rejectStatusCode`, and the diagnostics header contains `reason=no-valid-header, action=rejected`

#### Scenario: Source without headers
- **WHEN** `allowDirect` is `false` and a request arrives from a source without `headers`
- **THEN** the request is accepted, and the client IP is the address of the connection

### Requirement: Headers are read from the right
The plugin SHALL take from each header the first address, starting from the right, that is not in the `trustedIPs` of the source. It SHALL never use an address to the left of a value that is not an IP address.

#### Scenario: Forged address on the left
- **WHEN** the selected source sends `X-Forwarded-For: 1.1.1.1, 203.0.113.7, 198.51.100.20`, and only `198.51.100.20` is in its `trustedIPs`
- **THEN** the client IP is `203.0.113.7`

#### Scenario: X-Real-IP filled by Traefik
- **WHEN** the headers of a source are `X-Real-IP` and `X-Forwarded-For`, and `X-Real-IP` is the address of the connection
- **THEN** the client IP is taken from `X-Forwarded-For`

#### Scenario: CloudFront address with a port
- **WHEN** the selected source sends `CloudFront-Viewer-Address: 2001:db8::7:4653`
- **THEN** the client IP is `2001:db8::7`

### Requirement: Decisions are explained
The plugin SHALL write in `diagnosticsHeader` the source, where the IP came from, whether the request was rejected, and the address of the connection. The value SHALL NOT contain text sent by the client.

#### Scenario: Rejected request in the access log
- **WHEN** a direct request is rejected
- **THEN** the header in the access log is `source=direct, ip=connection, action=rejected, peer=` followed by the address of the connection

#### Scenario: Forged diagnostics
- **WHEN** a request arrives with its own value in `diagnosticsHeader`
- **THEN** the plugin replaces it

#### Scenario: Proxy after the rewrite
- **WHEN** `rewriteRemoteAddr` is `true` and a request arrives from `198.51.100.20`, an address of a source, with a valid header
- **THEN** the diagnostics header ends with `peer=198.51.100.20`

### Requirement: Unsafe or ambiguous configurations do not start
The plugin SHALL refuse to start without sources, or when a source has no unique name or no ranges. It SHALL also refuse to start with an option that does not exist, or with the same range in two sources.

#### Scenario: Configuration of an older version
- **WHEN** the configuration has `trustedIPs` and `processHeaders`, but no `sources`
- **THEN** the plugin returns an error that names the removed options and links to the upgrade guide

#### Scenario: Leftover special header
- **WHEN** the `headers` of a source include `clientAddress`
- **THEN** the plugin returns an error that asks to remove it

#### Scenario: Misspelled option
- **WHEN** the configuration has `allowDirects: false`
- **THEN** the plugin returns an error that names `allowDirects`

### Requirement: Backends receive no forged forwarded headers
The plugin SHALL delete the forwarded headers that Traefik manages, and SHALL calculate `X-Forwarded-Proto`, `X-Forwarded-Host` and `X-Forwarded-Port` from the connection. It SHALL keep the ones that the selected source lists in `keepForwardedHeaders`. `X-Real-IP` SHALL be the client IP.

#### Scenario: Forged protocol
- **WHEN** a direct request arrives without TLS and with `X-Forwarded-Proto: https`
- **THEN** the next handler receives `X-Forwarded-Proto: http`

#### Scenario: Forged client certificate through a source
- **WHEN** a request arrives from a source with `X-Forwarded-Tls-Client-Cert`
- **THEN** the next handler does not receive that header

#### Scenario: Protocol of a load balancer
- **WHEN** a source has `X-Forwarded-Proto` in `keepForwardedHeaders` and sends `X-Forwarded-Proto: https` without TLS
- **THEN** the next handler receives `X-Forwarded-Proto: https` and `X-Forwarded-Port: 443`

#### Scenario: Chain of addresses
- **WHEN** a source sends `X-Forwarded-For: 1.1.1.1, 203.0.113.7`, and `rewriteRemoteAddr` is `false`
- **THEN** the next handler receives `X-Forwarded-For: 203.0.113.7`

### Requirement: Backends receive no address header from an unknown origin
The plugin SHALL delete the headers of all the sources, except the one that gave the client IP, where it SHALL leave only that address. It SHALL delete the variants of these headers, of the forwarded headers and of the headers it writes. A variant has another character where the header has a dash.

#### Scenario: Header of a CDN on direct traffic
- **WHEN** a direct request arrives with `True-Client-IP: 1.1.1.1`, a header of a source
- **THEN** the next handler does not receive that header

#### Scenario: Forged part of the source header
- **WHEN** a source sends `True-Client-IP: 1.1.1.1, 203.0.113.7`
- **THEN** the next handler receives `True-Client-IP: 203.0.113.7`

#### Scenario: Variant of the client IP header
- **WHEN** a request arrives with `X_Real_IP: 1.1.1.1` or `X.Real.IP: 1.1.1.1`
- **THEN** the next handler does not receive that header
