# Independent review of `runtime.maxSearchAddr`

**Verdict: FAITHFUL**

Evidence SHA-256: `4bbb899b85a43a86939a48d5ebb69376d87c3bfc49c74ed17dcd8732736bb661`

Reviewed pinned Go 1.27.0 `src/runtime/mpagealloc.go:101`. Returns maxOffAddr, the highest 48-bit offset address mapped back to a virtual word. The literal values include both zero and nonzero arena offsets.

On darwin/arm64, the focused Lean build and all 61,127 native and Lean source rows passed with seeds 17, 2718 and 65537. The independent control checked eight native and sixteen Lean literal rows on that platform and rejected sixteen alternatives. Separate test subprocesses verify exit code 2 and the fatal bounds diagnostic for levels -2 and 9 for each indexed helper. The amd64 fixtures ran through Lean and are enabled for native replay on that architecture. [Independent control](../../../difftest/runtime/summary-index/review/main.go)
