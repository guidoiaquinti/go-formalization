# Independent review of `runtime.offAddrToLevelIndex`

**Verdict: FAITHFUL**

Evidence SHA-256: `029e6b2b3450b8bd1b02be4eb3b754c3d9d478a779a6ccae41dd502646089637`

Reviewed pinned Go 1.27.0 `src/runtime/mpagealloc.go:149–151`. Subtracts the arena offset as an unsigned word, then shifts by the selected level. The literal cases check a leaf cut and both modeled offsets.

On darwin/arm64, the focused Lean build and all 61,127 native and Lean source rows passed with seeds 17, 2718 and 65537. The independent control checked eight native and sixteen Lean literal rows on that platform and rejected sixteen alternatives. Separate test subprocesses verify exit code 2 and the fatal bounds diagnostic for levels -2 and 9 for each indexed helper. The amd64 fixtures ran through Lean and are enabled for native replay on that architecture. [Independent control](../../../difftest/runtime/summary-index/review/main.go)
