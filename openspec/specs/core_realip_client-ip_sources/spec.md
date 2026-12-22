# Client IP by source

## Purpose

Decide the client IP when direct traffic and proxies share an entrypoint, and explain the decision.

## Requirements

### Requirement: The connection selects the source
The plugin SHALL read only the headers of the first source whose `trustedIPs` contain the address of the connection.

#### Scenario: Header of another source
- **WHEN** a request arrives from a Cloudflare address with `CF-Connecting-IP: 203.0.113.7` and `True-Client-IP: 1.1.1.1`
- **THEN** the client IP is `203.0.113.7`

#### Scenario: Visitor with an address of another source
- **WHEN** a request arrives from an Akamai address, and `True-Client-IP` is an address of Cloudflare
- **THEN** the client IP is that address, and `CF-Connecting-IP` is not read

### Requirement: Other connections are direct traffic
The plugin SHALL use the address of the connection as the client IP when no source contains it, or when the selected source gives no valid IP address. When `allowDirect` is `false`, it SHALL reject with `rejectStatusCode` the connections that no source contains.

#### Scenario: Direct request with forged headers
- **WHEN** a request arrives from `203.0.113.7`, which is in no source, with `True-Client-IP: 1.1.1.1`
- **THEN** the client IP is `203.0.113.7`

#### Scenario: Header that is not an address
- **WHEN** the only header of the selected source contains `garbage`
- **THEN** the client IP is the address of the connection

#### Scenario: Direct request where only the CDN is accepted
- **WHEN** `allowDirect` is `false`, `rejectStatusCode` is `470`, and a request arrives from an address in no source
- **THEN** the response status is `470` and the request does not reach the next handler

### Requirement: Headers are read from the right
The plugin SHALL take from each header the first address, starting from the right, that is not in the `trustedIPs` of the source. It SHALL never use an address to the left of a value that is not an IP address.

#### Scenario: Forged address on the left
- **WHEN** the selected source sends `X-Forwarded-For: 1.1.1.1, 203.0.113.7, 198.51.100.20`, and only `198.51.100.20` is in its `trustedIPs`
- **THEN** the client IP is `203.0.113.7`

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
The plugin SHALL refuse to start without sources, or when a source has no unique name, no ranges or no headers.

#### Scenario: Configuration of an older version
- **WHEN** the configuration has `trustedIPs` and `processHeaders`, but no `sources`
- **THEN** the plugin returns an error that names the removed options and links to the upgrade guide

#### Scenario: Leftover special header
- **WHEN** the `headers` of a source include `clientAddress`
- **THEN** the plugin returns an error that asks to remove it

### Requirement: Direct traffic cannot forge forwarded headers
On connections that no source contains, the plugin SHALL delete the forwarded headers that Traefik manages, including their variants with underscores, and SHALL calculate `X-Forwarded-Proto`, `X-Forwarded-Host` and `X-Forwarded-Port` from the connection. It SHALL NOT change the forwarded headers of a source.

#### Scenario: Forged protocol
- **WHEN** a direct request arrives without TLS and with `X-Forwarded-Proto: https`
- **THEN** the next handler receives `X-Forwarded-Proto: http`

#### Scenario: Forged client certificate
- **WHEN** a direct request arrives with `X-Forwarded-Tls-Client-Cert`
- **THEN** the next handler does not receive that header

#### Scenario: Request from a source
- **WHEN** a request arrives from an address of a source with `X-Forwarded-Proto: https`
- **THEN** the next handler receives that header unchanged
