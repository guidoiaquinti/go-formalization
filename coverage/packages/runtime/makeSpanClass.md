# Independent review of `runtime.makeSpanClass`

**Verdict: FAITHFUL**

Evidence SHA-256: `622bdb19d4a34e121200659055a2b1e016045f2f1c8b0bb5010e0a7b82cb8a45`

Reviewed pinned Go 1.27.0 `src/runtime/mheap.go:580–582`. Shifts the supplied byte and appends the no-scan flag as its low bit. The 128 and 255 input cases distinguish eight-bit truncation and an independent low-bit flag.

On darwin/arm64, the focused Lean build and 60,912 direct native and Lean rows passed, including 912 boundaries and seeds 17, 2718 and 65537, plus 469 native size-class checks against ordinary division. The reviewer control passed six exact native and Lean rows and rejected six alternate receipts. Raw addresses are numeric inputs and are never dereferenced. [Independent control](../../../difftest/runtime/span-geometry/review/main.go)
