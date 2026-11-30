# Independent review of `runtime.spanClass.noscan`

**Verdict: FAITHFUL**

Evidence SHA-256: `d3d570aa5400f6165fd3ec57856411824c0ca7285ac5f977a11da92ec9009ed8`

Reviewed pinned Go 1.27.0 `src/runtime/mheap.go:590–592`. Uses the original packed low bit independently of the flag passed to makeSpanClass. Both an odd packed byte with a false requested flag and an even packed byte with a true requested flag are covered.

On darwin/arm64, the focused Lean build and 60,912 direct native and Lean rows passed, including 912 boundaries and seeds 17, 2718 and 65537, plus 469 native size-class checks against ordinary division. The reviewer control passed six exact native and Lean rows and rejected six alternate receipts. Raw addresses are numeric inputs and are never dereferenced. [Independent control](../../../difftest/runtime/span-geometry/review/main.go)
