# Test coverage

1. [judgement] Untested limits — `zzz_plugin_test.go` — status codes 400 and 599, names with `_`, and the options named in the error could change unnoticed
   Fix: Add the cases
   Status: done
   Argument: Tests added.
2. [judgement] Integration cases that prove little — `Test-Integration.ps1` — the first case and the disabled plugin would pass without the behavior they name
   Fix: Check the diagnostics header, and send the header that the source reads
   Status: done
   Argument: Both cases changed.
