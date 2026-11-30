# Independent review of `runtime.float64Inf`

**Verdict: FAITHFUL**

Evidence SHA-256: `a28869ed666cdad6dd8e975ef86579e91a9e0fbffd8be467df6d1a8e08507672`

Reviewed pinned Go 1.27.0 `src/runtime/histogram.go:155`. Reinterprets the uint64 literal as binary64 and returns `0x7ff0000000000000`. The kernel theorem matches the native bit cast on its entire nullary domain. The control rejects the opposite sign.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/runtime/time-histogram` checked both infinity helpers, all 163 boundary values, and 61,451 recording rows, including 1,451 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. `go run ./difftest/runtime/time-histogram/review` independently checks the entire boundary vector and fourteen literal recording rows and rejects 21 altered outcomes. [Independent control](../../../../difftest/runtime/time-histogram/review/main.go)
