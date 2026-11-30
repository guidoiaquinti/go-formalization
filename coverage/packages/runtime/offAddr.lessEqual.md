# Independent review of `runtime.offAddr.lessEqual`

**Verdict: FAITHFUL**

Evidence SHA-256: `29bf50deeff63e6b57614b279fee75f2ae6d7f5d1f8e78d0116dddabd8f8ca89`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:153–155`. Retains equality and compares both rebased words. The equal-word native receipt rejects strict comparison. The nonzero-offset Lean control observes reversed order across the cut.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/runtime/address-range` matched all 60,512 rows using seeds 17, 2718 and 65537. Nine independent literal native cases and fifteen Lean cases rejected fifteen alternatives on darwin/arm64. The control also includes native literals around the pinned amd64 cut and compares its offset with the runtime constant when run on amd64. [Independent control](../../../difftest/runtime/address-range/review/main.go)
