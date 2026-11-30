# Independent review of `runtime.mspan.objIndex`

**Verdict: FAITHFUL**

Evidence SHA-256: `c2130af4cf01fbaad2cc0f2ffa9119b8011aa26dfba995c44035879de1f525d6`

Reviewed pinned Go 1.27.0 `src/runtime/mbitmap.go:1227–1229`. Subtracts the raw span base before multiplying. Direct fixtures distinguish a relative offset from the original address and confirm the wrap when the input address is numerically below the base.

On darwin/arm64, the focused Lean build and 60,912 direct native and Lean rows passed, including 912 boundaries and seeds 17, 2718 and 65537, plus 469 native size-class checks against ordinary division. The reviewer control passed six exact native and Lean rows and rejected six alternate receipts. Raw addresses are numeric inputs and are never dereferenced. [Independent control](../../../difftest/runtime/span-geometry/review/main.go)
