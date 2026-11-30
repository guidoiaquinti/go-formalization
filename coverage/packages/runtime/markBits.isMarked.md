# Independent review of `runtime.markBits.isMarked`

**Verdict: FAITHFUL**

Evidence SHA-256: `63e25217813a2c57ab2651b1089acaa7bd5bbda3ab3a99a9c83bd5818c7ab7a3`

Reviewed pinned Go 1.27.0 `src/runtime/mbitmap.go:1238–1240`. Tests nonzero overlap, including for a zero mask or a mask with several bits. The exact checks distinguish any-bit overlap from requiring all bits.

The focused Lean build and all 65,536 byte/mask pairs passed on pinned darwin/arm64, with the index drawn from eight rotating uint64 boundary values. The independent control passed six Lean literals and six alternate checks, four native single-step cases, and one native trace over two adjacent live bytes with a third sentinel. Concurrency and memory ordering remain outside the isolated model. [Independent control](../../../difftest/runtime/mark-bits/review/main.go)
