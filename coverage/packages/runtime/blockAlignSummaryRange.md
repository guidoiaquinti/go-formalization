# Independent review of `runtime.blockAlignSummaryRange`

**Verdict: FAITHFUL**

Evidence SHA-256: `fb9ea6fb3291a152190b8b6fd63f7340163c8e3e4a441ef7957bdd406e204817`

Reviewed pinned Go 1.27.0 `src/runtime/mpagealloc.go:181–184`. Uses the level-specific radix width. The controls distinguish the root radix from the leaf radix, and check that the upper word wraps to zero when rounding above the maximum.

On darwin/arm64, the focused Lean build and all 61,127 native and Lean source rows passed with seeds 17, 2718 and 65537. The independent control checked eight native and sixteen Lean literal rows on that platform and rejected sixteen alternatives. Separate test subprocesses verify exit code 2 and the fatal bounds diagnostic for levels -2 and 9 for each indexed helper. The amd64 fixtures ran through Lean and are enabled for native replay on that architecture. [Independent control](../../../difftest/runtime/summary-index/review/main.go)
