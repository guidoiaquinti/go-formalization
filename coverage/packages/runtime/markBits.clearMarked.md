# Independent review of `runtime.markBits.clearMarked`

**Verdict: FAITHFUL**

Evidence SHA-256: `1f13f3468762bb016d5b62d0627543120e6c115ffb71efa5e240411706cbd9c4`

Reviewed pinned Go 1.27.0 `src/runtime/mbitmap.go:1256–1261`. ANDs with the complement of the mask. Distinct preexisting bits and adjacent bytes survive the clear. A zero mask preserves the entire target byte.

The focused Lean build and all 65,536 byte/mask pairs passed on pinned darwin/arm64, with the index drawn from eight rotating uint64 boundary values. The independent control passed six Lean literals and six alternate checks, four native single-step cases, and one native trace over two adjacent live bytes with a third sentinel. Concurrency and memory ordering remain outside the isolated model. [Independent control](../../../difftest/runtime/mark-bits/review/main.go)
