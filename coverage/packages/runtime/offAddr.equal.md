# Independent review of `runtime.offAddr.equal`

**Verdict: FAITHFUL**

Evidence SHA-256: `969fcffcf9e4321eefdec8423e67a385970f5094a3c61ea536878044554d5f90`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:158–162`. Compares exact raw word identity. Native witnesses cover equal nonzero words and unequal endpoints around the unsigned top bit.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/runtime/address-range` matched all 60,512 rows using seeds 17, 2718 and 65537. Nine independent literal native cases and fifteen Lean cases rejected fifteen alternatives on darwin/arm64. The control also includes native literals around the pinned amd64 cut and compares its offset with the runtime constant when run on amd64. [Independent control](../../../difftest/runtime/address-range/review/main.go)
