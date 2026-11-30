# Independent review of `runtime.offAddr.lessThan`

**Verdict: FAITHFUL**

Evidence SHA-256: `54c092345f954f27bb36ec16b92f67751386707b0fbcde47f778e73cd086f86d`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:147–149`. Uses strict unsigned comparison after rebasing both addresses. Native checks distinguish unsigned ordering at the top bit, and independent Lean-only cases move the comparison cut using nonzero arena offset.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/runtime/address-range` matched all 60,512 rows using seeds 17, 2718 and 65537. Nine independent literal native cases and fifteen Lean cases rejected fifteen alternatives on darwin/arm64. The control also includes native literals around the pinned amd64 cut and compares its offset with the runtime constant when run on amd64. [Independent control](../../../difftest/runtime/address-range/review/main.go)
