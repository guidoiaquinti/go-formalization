# Independent review of `runtime.addrsToSummaryRange`

**Verdict: FAITHFUL**

Evidence SHA-256: `15f9fcc4a814eb8fc59d0a9f56dcf23fd37de20f8f7a35f8a2de9b8e90d8a637`

Reviewed pinned Go 1.27.0 `src/runtime/mpagealloc.go:164–176`. Shifts the lower endpoint and one less than the exclusive upper endpoint, then restores exclusivity by incrementing the result. The literal cases distinguish a limit exactly on the next boundary from a one-byte overrun and cover unsigned subtraction at the offset origin.

On darwin/arm64, the focused Lean build and all 61,127 native and Lean source rows passed with seeds 17, 2718 and 65537. The independent control checked eight native and sixteen Lean literal rows on that platform and rejected sixteen alternatives. Separate test subprocesses verify exit code 2 and the fatal bounds diagnostic for levels -2 and 9 for each indexed helper. The amd64 fixtures ran through Lean and are enabled for native replay on that architecture. [Independent control](../../../difftest/runtime/summary-index/review/main.go)
