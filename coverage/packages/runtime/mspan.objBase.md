# Independent review of `runtime.mspan.objBase`

**Verdict: FAITHFUL**

Evidence SHA-256: `628906653c88f34040f7ba7890e2e05556a1e3bc1793af9db58e7866049fbbea`

Reviewed pinned Go 1.27.0 `src/runtime/mbitmap.go:342–344`. Adds the scaled relative index to the base with unsigned wrapping. A fixture wrapping over the word maximum has exact result 10. The normal size-class checks use integer division as an independent oracle.

On darwin/arm64, the focused Lean build and 60,912 direct native and Lean rows passed, including 912 boundaries and seeds 17, 2718 and 65537, plus 469 native size-class checks against ordinary division. The reviewer control passed six exact native and Lean rows and rejected six alternate receipts. Raw addresses are numeric inputs and are never dereferenced. [Independent control](../../../difftest/runtime/span-geometry/review/main.go)
