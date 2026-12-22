# Explore
## Concepts
- `IpLookupHelper` (`iplookup.go`): stores CIDRs and answers whether an address is covered.
- `Plugin` (`plugin.go`): builds the helper once in `New` and reads it in `isTrustedIP`. Nothing changes the helper after `New`.
- `iplookup.Helper` (library, v1.0.15): `New`, `AddCIDR(cidr, metadata)`, `Contains(ip)`. Same tree walk, plus a lock and a text label per prefix.
- Call sites: 2 in production (`New`, `isTrustedIP`), both in `plugin.go`. Searched every tracked Go file.
- Reproduce: compared both lookups on 1,000,000 random addresses with up to 8 random CIDRs each, mixing IPv4, IPv6 and IPv4-mapped forms. No difference in match or prefix length. Both also agree on `0.0.0.0/0`, `::/0`, `::ffff:0:0/96` and rejected entries.
- Outside facts used: the library's own tests run the package in Yaegi. This repository's integration tests load the plugin in Traefik.

## Decisions
- Chosen: call the library directly from `plugin.go`. No wrapper type.
- Chosen: `AddCIDR`, not `AddEntry`. `AddEntry` also accepts bare addresses, which `trustedIPs` rejects today.
- Chosen: commit `vendor/`. Traefik loads a plugin's dependencies from there and does not download them.
- Rejected: keep `IpLookupHelper` as an alias. Nothing outside this repository is known to import it.
- no live contract

## Open questions
- Q: Is the exported `IpLookupHelper` used by other modules?
  Rank: bounded asked — 2 production call sites found in this repository; `requirement.md` Desired removes the custom lookup
  Decision: assumed — no. This module is a Traefik plugin, not a library. Remove it without an alias.
  By: explore
