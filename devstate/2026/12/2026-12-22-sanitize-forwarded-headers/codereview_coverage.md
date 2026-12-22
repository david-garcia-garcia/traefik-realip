# Test coverage

1. [judgement] Misleading error hidden by the test — `zzz_sources_test.go:99` — without `trustAll: false` the error recommended an option that sources rejects
   Fix: Check sources first and keep `rewriteRemoteAddr` on in the test
   Status: done
   Argument: Order changed and test updated.
