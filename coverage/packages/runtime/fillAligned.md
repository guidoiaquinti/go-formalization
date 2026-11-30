# Independent review of `runtime.fillAligned`

**Verdict: FAITHFUL**

Evidence SHA-256: `87428ef2390a7213e74c3a29f4b9eb8f68d8055b7a2cac019d9ff0c2daebcf90`

Reviewed pinned Go 1.27.0 `src/runtime/mgcscavenge.go:823–870`. For the seven valid power-of-two widths through 64, the cascading shifts fill entire aligned groups when any bit is occupied. Literal controls distinguish keeping the sparse input, filling an all-zero group and accepting an invalid width.

On darwin/arm64, the focused Lean build and all 61,292 direct native and Lean rows passed, including 1,292 boundary cases and seeds 17, 2718 and 65537. The independent control checked 13 native rows and 16 Lean rows, eight alternative receipts and three exact fatal diagnostics with exit status 2. The native bridge reported an inactive huge-page predicate (zero pages). [Independent control](../../../difftest/runtime/scavenge-bitmap/review/main.go)
