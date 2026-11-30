# Independent review of `runtime.atomicOffAddr.StoreUnmark`

**Verdict: FAITHFUL**

Evidence SHA-256: `4b7cedf23697b8b0af71ed9f64bbfae95ec4ccb684aa65221f8d5966bac3927a`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:211–213`. Compares the current bits to the negated expected offset and writes the new offset only on a match. Cases distinguish a stale expected address, successful unmarking, and negation at the signed minimum.

On darwin/arm64, the focused Lean build and all 60,512 native and Lean rows passed with seeds 17, 2718 and 65537. The independent control checked nine native and eighteen Lean literal cases and rejected eighteen alternatives. The amd64 arena offset profile ran through Lean. Concurrent interference and memory ordering are outside the reviewed claim. [Independent control](../../../difftest/runtime/atomic-offaddr/review/main.go)
