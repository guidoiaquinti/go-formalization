# Independent review of `runtime.mspan.base`

**Verdict: FAITHFUL**

Evidence SHA-256: `2353d463f92de5e9cf2b3fc6849fbe73b35f72cdb9a4de9370f8eb01646adcdf`

Reviewed pinned Go 1.27.0 `src/runtime/mheap.go:518–520`. Returns the stored machine word without alignment or masking. The literal fixtures retain both a small non-page-aligned base and a base near the maximum word.

On darwin/arm64, the focused Lean build and 60,912 direct native and Lean rows passed, including 912 boundaries and seeds 17, 2718 and 65537, plus 469 native size-class checks against ordinary division. The reviewer control passed six exact native and Lean rows and rejected six alternate receipts. Raw addresses are numeric inputs and are never dereferenced. [Independent control](../../../difftest/runtime/span-geometry/review/main.go)
