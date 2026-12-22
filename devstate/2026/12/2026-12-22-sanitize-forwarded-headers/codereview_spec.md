# Spec

1. [judgement] Uneven fallback — `plugin.go:271` — an invalid `Depth` value ended the search, an invalid `RightmostUntrusted` one did not
   Fix: Pick one behavior for sources and test it
   Status: done
   Argument: An invalid value moves on to the next header. Test added.
