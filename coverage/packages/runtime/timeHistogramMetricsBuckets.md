# Independent review of `runtime.timeHistogramMetricsBuckets`

**Verdict: FAITHFUL**

Evidence SHA-256: `0d3946194154c3b3b40bbc1ae009f69388fe0cc54976edd1301d6374ad9def55`

Reviewed pinned Go 1.27.0 `src/runtime/histogram.go:168`. The Lean construction covers all 163 array positions, including the finite cutoff at 2^47 nanoseconds immediately before positive infinity. Integer nanosecond cutoffs are exactly representable as binary64 before division by one billion. The control independently derives the complete vector with exponent scaling and rejects precision loss at 64 ns, skipped scaling, the incorrect overflow cutoff, and changed sentinels.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/runtime/time-histogram` checked both infinity helpers, all 163 boundary values, and 61,451 recording rows, including 1,451 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. `go run ./difftest/runtime/time-histogram/review` independently checks the entire boundary vector and fourteen literal recording rows and rejects 21 altered outcomes. [Independent control](../../../../difftest/runtime/time-histogram/review/main.go)
