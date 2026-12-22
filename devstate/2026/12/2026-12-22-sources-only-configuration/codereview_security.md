# Security

1. [hard] CWE-348, A06:2025 Insecure Design, unsafe migration — `README.md` Upgrading — an old list with several CDNs could be copied into one source
   Fix: Ask for one source per CDN
   Status: done
   Argument: Added before the table, with a link to the reason.
2. [hard] CWE-348, A06:2025 Insecure Design, unsafe migration — `README.md` Upgrading — nothing overwrites the old `trustedHeader`, so visitors can send it
   Fix: Warn that backends must stop reading it
   Status: done
   Argument: Added next to the `headerName` warning.
3. [judgement] CWE-348, A06:2025 Insecure Design, unsafe suggestion — `README.md` Upgrading — `0.0.0.0/0` selects the leftmost address
   Fix: Remove the suggestion
   Status: done
   Argument: The guide now says not to use it.
