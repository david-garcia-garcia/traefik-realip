# Security

1. [hard] CWE-348, A06:2025 Insecure Design, wrong default documented — `README.md:185` — a reader would leave `depth` out and use the address the client can forge
   Fix: Say that `depth` or `strategy` must always be written without sources
   Status: done
   Argument: README corrected.
2. [judgement] CWE-348, A06:2025 Insecure Design, repeated header — `plugin.go:456` — `depth: 0` read only the first line, which the client may have sent
   Fix: Join every line when sources is set
   Status: done
   Argument: Lines are joined for sources only. Test added.
