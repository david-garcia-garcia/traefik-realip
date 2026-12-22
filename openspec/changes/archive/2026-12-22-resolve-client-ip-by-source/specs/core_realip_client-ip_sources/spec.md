# Client IP by source

## Purpose

Decide the client IP when direct traffic and several proxies share an entrypoint.

## ADDED Requirements

### Requirement: The connection selects the source
When `sources` is configured, the plugin SHALL read only the headers of the first source whose `trustedIPs` contain the address of the connection.

#### Scenario: Header of another source
- **WHEN** a request arrives from a Cloudflare address with `CF-Connecting-IP: 203.0.113.7` and `True-Client-IP: 1.1.1.1`
- **THEN** the client IP is `203.0.113.7`

#### Scenario: Visitor with an address of another source
- **WHEN** a request arrives from an Akamai address, and `True-Client-IP` is an address of Cloudflare
- **THEN** the client IP is that address, and `CF-Connecting-IP` is not read

### Requirement: Other connections are direct traffic
The plugin SHALL use the address of the connection as the client IP when no source contains it, or when the selected source gives no valid IP address.

#### Scenario: Direct request with forged headers
- **WHEN** a request arrives from `203.0.113.7`, which is in no source, with `True-Client-IP: 1.1.1.1`
- **THEN** the client IP is `203.0.113.7`

#### Scenario: Header that is not an address
- **WHEN** the only header of the selected source contains `garbage`
- **THEN** the client IP is the address of the connection

### Requirement: Ambiguous configurations do not start
The plugin SHALL refuse to start when `sources` is combined with `trustAll: true`, `trustedIPs` or custom `processHeaders`, or when a source has no ranges or no headers.

#### Scenario: Leftover option
- **WHEN** `sources` and `trustedIPs` are both set
- **THEN** the plugin returns an error that names the option
