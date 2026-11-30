# Independent review of `runtime.addrRange.contains`

**Verdict: FAITHFUL**

Evidence SHA-256: `501e934bc8ad9e6080f4a3791689093c4af1bc3fca74347aad7ff3b1b1ef7c22`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:52–54`. Uses an inclusive base and exclusive limit. The native rows cover both boundaries and reversed endpoints. The Lean-only rows additionally check rebasing across the word wrap.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/runtime/address-range` matched all 60,512 rows using seeds 17, 2718 and 65537. Nine independent literal native cases and fifteen Lean cases rejected fifteen alternatives on darwin/arm64. The control also includes native literals around the pinned amd64 cut and compares its offset with the runtime constant when run on amd64. [Independent control](../../../difftest/runtime/address-range/review/main.go)
