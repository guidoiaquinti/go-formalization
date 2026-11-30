# Independent review of `runtime.timeHistogram.record`

**Verdict: FAITHFUL**

Evidence SHA-256: `acd0de4d9acdcce32c2b53814d3db5e8343a4c13bbef55da75dcb60b18374f47`

Reviewed pinned Go 1.27.0 `src/runtime/histogram.go:105`. Negative durations update only underflow. The bit length selects a bucket and the following two bits pick its sub-bucket. The exact threshold is 2^47 ns. The native overlay checks every counter for a change on each call and verifies modulo-2^64 addition. Fixed independent cases straddle the first sub-bucket, the 256 and 512 ns cutoffs, and overflow, with wrapping in each counter family. The scope is one update on a local histogram.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/runtime/time-histogram` checked both infinity helpers, all 163 boundary values, and 61,451 recording rows, including 1,451 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. `go run ./difftest/runtime/time-histogram/review` independently checks the entire boundary vector and fourteen literal recording rows and rejects 21 altered outcomes. [Independent control](../../../../difftest/runtime/time-histogram/review/main.go)
