# Tasks

## 1. Resolution

- [ ] 1.1 Select the source by the most specific range, and refuse the same range twice
- [ ] 1.2 Read `X-Real-IP`, `CloudFront-Viewer-Address` and addresses in brackets
- [ ] 1.3 Add `requireHeader` and sources without headers

## 2. Cleaning

- [ ] 2.1 Reset the forwarded headers of a source, with `keepForwardedHeaders`
- [ ] 2.2 Delete the headers of the sources and the variants of the plugin's headers

## 3. Configuration

- [ ] 3.1 Refuse unknown options
- [ ] 3.2 Accept addresses without a prefix
- [ ] 3.3 Share the ranges between routers, and measure it in Traefik

## 4. Verification and documentation

- [ ] 4.1 Cover the faults in the integration tests, and run them in Traefik
- [ ] 4.2 Update `README.md` and `docs/client-ip.md`, with the upgrade steps
