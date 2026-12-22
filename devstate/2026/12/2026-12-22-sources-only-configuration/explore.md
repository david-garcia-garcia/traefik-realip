# Explore
## Concepts
- `Plugin.resolve` (`plugin.go`): picks the source and the header.
- `rightmostUntrusted` (`plugin.go`): one address and a list of addresses are the same walk.
- Outside facts used: Traefik v3.8.3 source.
  - The access log keeps a reference to the request headers and reads them when the request ends, so a rejected request shows what the plugin wrote.
  - Plugin options that do not exist are ignored without an error.
  - Entrypoint middlewares apply to every router of the entrypoint, internal ones included. Requests without a router skip them.

## Decisions
- Chosen: one walk for every header, from the right, skipping the ranges of the source.
- Chosen: a missing `sources` is an error that names the removed options and links to the upgrade guide.
- Chosen: `clientAddress` inside `headers` is an error. As a normal header, a visitor could send it.
- Chosen: diagnostics only contain fixed text and names from the configuration, never text from the request.
- Rejected: status 421 by default. Browsers may retry the request.
- Live contract: which address is the client IP, and what the plugin accepts as configuration.

## Open questions
- Q: Is breaking every existing configuration acceptable?
  Rank: breaking asked — `requirement.md` Desired "`sources` is the only configuration"
  Decision: resolved — yes, by the owner, while the plugin is in beta.
  By: owner
- Q: Which status code rejects direct traffic?
  Rank: additive asked — `requirement.md` Desired names the option
  Decision: resolved — configurable, 403 by default.
  By: owner
- Q: Should source names be mandatory?
  Rank: additive asked — new requirement on `sources`, which is not released yet
  Decision: assumed — yes, and unique, because diagnostics use them.
  By: explore
