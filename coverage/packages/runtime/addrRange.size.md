# Independent review of `runtime.addrRange.size`

**Verdict: FAITHFUL**

Evidence SHA-256: `6b75fd65f19d4d9f37f23a0c5c4e86f341edd88335e61c4358d393082332e3a4`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:42–49`. Returns zero for reversed or equal endpoints and limit minus base for increasing endpoints. Tests distinguish zero from wrapped subtraction on reversed native endpoints and cover a positive modular size in the nonzero-offset projection.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/runtime/address-range` matched all 60,512 rows using seeds 17, 2718 and 65537. Nine independent literal native cases and fifteen Lean cases rejected fifteen alternatives on darwin/arm64. The control also includes native literals around the pinned amd64 cut and compares its offset with the runtime constant when run on amd64. [Independent control](../../../difftest/runtime/address-range/review/main.go)
