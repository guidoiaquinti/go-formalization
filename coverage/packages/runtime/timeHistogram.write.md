# Independent review of `runtime.timeHistogram.write`

**Verdict: FAITHFUL**

Evidence SHA-256: `cc3fdfd71bd1e76240123141bf46e6d8518daa3693500fc7a1ac04114da64afb`

Reviewed pinned Go 1.27.0 `src/runtime/histogram.go:138`. All 162 counters, including underflow and overflow, appear as separate output entries in order; values already in a reused count slice are overwritten. A shorter count slice is replaced, and a value of the wrong kind gets a new histogram. A positional witness distinguishes the final regular count from overflow and places underflow first. Serial loads only are in scope.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/runtime/histogram-export` matched 386 fixed and positional rows and 120,000 sampled rows at seeds 17, 2718 and 65537. `go run ./difftest/runtime/histogram-export/review` passed nine independent literal cases and rejected nine alternatives. Two supplemental native nil-bucket cases passed. [Independent control](../../../../difftest/runtime/histogram-export/review/main.go)
