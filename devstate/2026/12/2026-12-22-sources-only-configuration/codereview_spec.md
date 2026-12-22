# Spec

1. [judgement] Invalid hop skipped — `plugin.go` `rightmostUntrusted` — a port without an address was treated as an empty hop, and the walk went on to the left
   Fix: Skip only blank hops
   Status: done
   Argument: Fixed. Test added.
2. [judgement] Valid configuration refused — `plugin.go` `newSources` — a comma list of headers with spaces did not start
   Fix: Trim each name
   Status: done
   Argument: Fixed. Test added.
