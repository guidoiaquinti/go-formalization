# Independent review of `runtime.atomicOffAddr.StoreMarked`

**Verdict: FAITHFUL**

Evidence SHA-256: `7fe98f0c9ba0732f6dc7e29484cd0184108564cfed7663ff722cb7eeeb54997f`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:217–219`. Stores the two’s-complement negation of the offset, including zero and the signed minimum. The literal cases distinguish negation from keeping positive bits or setting a sign flag separately.

On darwin/arm64, the focused Lean build and all 60,512 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked nine native and eighteen Lean literal cases and rejected eighteen alternatives. The amd64 arena offset profile ran through Lean. Concurrent interference and memory ordering are outside the reviewed claim. [Independent control](../../../difftest/runtime/atomic-offaddr/review/main.go)
