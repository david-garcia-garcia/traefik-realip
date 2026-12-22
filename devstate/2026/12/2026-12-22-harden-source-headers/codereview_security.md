# Security

1. [hard] Forged part of the source header — `forwarded_headers.go` `cleanHeaders` — the header that gave the client IP reached the backend with the address written by the visitor, when the proxy adds its value instead of overwriting it (CWE-348, A01:2025)
   Fix: Leave only the client IP in that header
   Status: done
   Argument: `cleanHeaders` overwrites it, with a unit test for one and two header lines.
