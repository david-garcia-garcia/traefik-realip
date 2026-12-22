# User `processHeaders` inherit from the default list

IssueKey: 2026-12-22-sanitize-forwarded-headers
Size: large
Action: note

## Why this follow-up
Traefik decodes the plugin settings over `CreateConfig`, which returns four default headers with `depth: -1`. A user entry without `depth` inherits `-1`, the leftmost address, which the client can forge. Older Traefik versions (v3.5.0) also keep the default entries after a shorter user list. v3.8.3 cuts the list.

## Why it was not taken
Returning no defaults changes the address chosen in installations that omit `depth`. That needs its own release note.

## Risks
Until then, a list without `depth` or `strategy` trusts a value written by the client. `sources` is not affected.
