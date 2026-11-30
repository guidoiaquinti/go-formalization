# Independent review of `runtime.atomicOffAddr.Load`

**Verdict: FAITHFUL**

Evidence SHA-256: `5d2f69d3da14f3a018315385904a2ef252302cbbeab58834b90cc3d1efe1916c`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:223–231`. Uses the sign bit to classify stored words and adds the arena offset after conditionally negating. Literal cases check both profiles, wrap at the signed minimum and the unmarked zero result.

On darwin/arm64, the focused Lean build and all 60,512 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked nine native and eighteen Lean literal cases and rejected eighteen alternatives. The amd64 arena offset profile ran through Lean. Concurrent interference and memory ordering are outside the reviewed claim. [Independent control](../../../difftest/runtime/atomic-offaddr/review/main.go)
