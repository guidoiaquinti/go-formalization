# Independent review of `runtime.mspan.divideByElemSize`

**Verdict: FAITHFUL**

Evidence SHA-256: `54d76191829ffe59d176c556641357b43b64f75779a7054ac4f9440ae1c73e85`

Reviewed pinned Go 1.27.0 `src/runtime/mbitmap.go:1211–1222`. Uses the high half of a wrapped 64-bit multiplication. The explicit zero element-size and zero multiplier cases confirm that the element size does not take part in this calculation.

On darwin/arm64, the focused Lean build and 60,912 direct native and Lean rows passed, including 912 boundaries and seeds 17, 2718 and 65537, plus 469 native size-class checks against ordinary division. The reviewer control passed six exact native and Lean rows and rejected six alternate receipts. Raw addresses are numeric inputs and are never dereferenced. [Independent control](../../../difftest/runtime/span-geometry/review/main.go)
