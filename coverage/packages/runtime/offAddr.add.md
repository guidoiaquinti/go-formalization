# Independent review of `runtime.offAddr.add`

**Verdict: FAITHFUL**

Evidence SHA-256: `cde288eb2a3696fd8885788ffe087de59d423215880ea85cce7c04675f6d75e3`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:130–132`. Adds a raw address and byte offset with unsigned wrap. The literal maximum-word plus one witness returns zero.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/runtime/address-range` matched all 60,512 rows using seeds 17, 2718 and 65537. Nine independent literal native cases and fifteen Lean cases rejected fifteen alternatives on darwin/arm64. The control also includes native literals around the pinned amd64 cut and compares its offset with the runtime constant when run on amd64. [Independent control](../../../difftest/runtime/address-range/review/main.go)
