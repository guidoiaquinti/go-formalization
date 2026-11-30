# Independent review of `runtime.metricValue.float64HistOrInit`

**Verdict: FAITHFUL**

Evidence SHA-256: `f6ff39c76f52b428f088bb6bf535701626ba04575acb9e89b3a63f1657621085`

Reviewed pinned Go 1.27.0 `src/runtime/metrics.go:955`. Initialization reuses a valid histogram object and retains its count storage only when the supplied bucket length matches. It installs the supplied slice before allocating counts, so empty buckets panic after histogram publication. Fixed checks distinguish nil counts from a nonnil empty slice. Separate native nil-bucket cases verify publication order, scalar preservation and retained count backing on the panic path.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/runtime/histogram-export` matched 386 fixed and positional rows and 120,000 sampled rows at seeds 17, 2718 and 65537. `go run ./difftest/runtime/histogram-export/review` passed nine independent literal cases and rejected nine alternatives. Two supplemental native nil-bucket cases passed. [Independent control](../../../../difftest/runtime/histogram-export/review/main.go)
