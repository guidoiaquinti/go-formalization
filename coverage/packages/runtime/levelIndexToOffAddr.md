# Independent review of `runtime.levelIndexToOffAddr`

**Verdict: FAITHFUL**

Evidence SHA-256: `12e7381660e8f3f314b176516e4754cf3bf4ceb2cab1b7abb5b83d9e29222fb6`

Reviewed pinned Go 1.27.0 `src/runtime/mpagealloc.go:155–157`. Reinterprets a signed index as an unsigned word, shifts with wrap, and adds the arena offset. The literal high-bit and all-bits-set inputs distinguish the signed bit-pattern path.

On darwin/arm64, the focused Lean build and all 61,127 native and Lean source rows passed with seeds 17, 2718 and 65537. The independent control checked eight native and sixteen Lean literal rows on that platform and rejected sixteen alternatives. Separate test subprocesses verify exit code 2 and the fatal bounds diagnostic for levels -2 and 9 for each indexed helper. The amd64 fixtures ran through Lean and are enabled for native replay on that architecture. [Independent control](../../../difftest/runtime/summary-index/review/main.go)
