# Tasks

## 1. Resolution

- [x] 1.1 Select the source by the most specific range, and refuse the same range twice
- [x] 1.2 Read `X-Real-IP`, `CloudFront-Viewer-Address` and addresses in brackets
- [x] 1.3 Add `requireHeader` and sources without headers

## 2. Cleaning

- [x] 2.1 Reset the forwarded headers of a source, with `keepForwardedHeaders`
- [x] 2.2 Delete the headers of the sources and the variants of the plugin's headers

## 3. Configuration

- [x] 3.1 Refuse unknown options
- [x] 3.2 Accept addresses without a prefix
- [x] 3.3 Share the ranges between routers, and measure it in Traefik

## 4. Verification and documentation

- [x] 4.1 Cover the faults in the integration tests, and run them in Traefik
- [x] 4.2 Update `README.md` and `docs/client-ip.md`, with the upgrade steps
