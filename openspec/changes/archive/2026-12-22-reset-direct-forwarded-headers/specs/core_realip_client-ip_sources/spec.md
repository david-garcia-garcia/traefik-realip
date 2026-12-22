## ADDED Requirements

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
