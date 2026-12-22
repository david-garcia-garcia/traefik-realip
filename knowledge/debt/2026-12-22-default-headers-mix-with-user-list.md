# Default `processHeaders` mix with the user's list

IssueKey: 2026-12-22-sanitize-forwarded-headers
Size: large
Action: note

## Why this follow-up
Traefik decodes the plugin settings over `CreateConfig`, which returns four default headers. A shorter user list replaces only the first entries. With `processHeaders: [True-Client-IP]`, the plugin also reads `X-Real-IP` and `CF-Connecting-IP`.

## Why it was not taken
Returning no defaults changes the result for installations that rely on the leftover entries, and changes the default `depth` from `-1` to `0`. That needs its own release note.

## Risks
A client can send one of the leftover headers through a trusted proxy that does not remove it. Ending the list with `clientAddress` avoids it, because later entries are never reached.
