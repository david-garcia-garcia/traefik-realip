## MODIFIED Requirements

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
