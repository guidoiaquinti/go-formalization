# Independent review of `runtime.spanClass.sizeclass`

**Verdict: FAITHFUL**

Evidence SHA-256: `06b12930cf989f773c73c1e69941acdffa11a81633fffa20c28b56c2687b47f2`

Reviewed pinned Go 1.27.0 `src/runtime/mheap.go:585–587`. Shifts the packed byte right before converting to int8, so 255 is class 127. Fixtures with high bits set distinguish unsigned shifting from treating the packed byte as signed.

On darwin/arm64, the focused Lean build and 60,912 direct native and Lean rows passed, including 912 boundaries and seeds 17, 2718 and 65537, plus 469 native size-class checks against ordinary division. The reviewer control passed six exact native and Lean rows and rejected six alternate receipts. Raw addresses are numeric inputs and are never dereferenced. [Independent control](../../../difftest/runtime/span-geometry/review/main.go)
