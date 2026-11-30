# Independent review of `runtime.atomicOffAddr.StoreMin`

**Verdict: FAITHFUL**

Evidence SHA-256: `1c0e4e53afcfbe40d44404e0512cd3338bf0f253e06efd833b4619bbf490c747`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:194–205`. Uses signed ordering after subtracting the arena offset. Independent cases compare positive candidates in each direction and choose a negative candidate even when its raw unsigned word is larger.

On darwin/arm64, the focused Lean build and all 60,512 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked nine native and eighteen Lean literal cases and rejected eighteen alternatives. The amd64 arena offset profile ran through Lean. Concurrent interference and memory ordering are outside the reviewed claim. [Independent control](../../../difftest/runtime/atomic-offaddr/review/main.go)
