# Independent review of `go/doc/comment.parseSpans`

**Verdict: FAITHFUL**

Evidence SHA-256: `0c18f4e45fb0c27c246e508aa792ffc46f77238350aad74df43aff1cc6c15f6f`

The event specification classifies the indented run, trims trailing empty lines, includes the adjacent closing brace, and gives trailing list markers priority over a single code opener during repair. It accounts for retries without including them in the emitted span list. The equivalence theorem uses the pinned modeled predicates and existing bounds guards. Lean rejected a change to the event rule that always omitted the adjacent brace.

The scoped comparison passed 60,020 cases on Go 1.27.0 darwin/arm64, with PCG seeds 17, 2718 and 65537 on stream 0. All four reviewer controls passed, including the forced retry and adjacent-brace fixture. Native int overflow and panic payloads remain outside scope.

Run `make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=parseSpans`.
