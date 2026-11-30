# Independent review of `runtime.markBits.setMarked`

**Verdict: FAITHFUL**

Evidence SHA-256: `95167dbfdc3a72106ee0983374119f77599b6c5ca1e5219328d1ca5df0fab5c1`

Reviewed pinned Go 1.27.0 `src/runtime/mbitmap.go:1243–1248`. Uses the atomic byte OR operation. In isolated execution, setting the requested mask preserves other bits in the addressed byte and leaves adjacent sentinels unchanged.

The focused Lean build and all 65,536 byte/mask pairs passed on pinned darwin/arm64, with the index drawn from eight rotating uint64 boundary values. The independent control passed six Lean literals and six alternate checks, four native single-step cases, and one native trace over two adjacent live bytes with a third sentinel. Concurrency and memory ordering remain outside the isolated model. [Independent control](../../../difftest/runtime/mark-bits/review/main.go)
