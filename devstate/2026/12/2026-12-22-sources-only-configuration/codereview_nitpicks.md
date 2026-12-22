# Nitpicks

1. [judgement] Clear conditions — `plugin.go` `ServeHTTP` — the check for a header before rewriting repeats what `rewriteRemoteAddr` decides
   Fix: Remove the condition
   Status: skipped
   Argument: It says that only an address from a header is written.
