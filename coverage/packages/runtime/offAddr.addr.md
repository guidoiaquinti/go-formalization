# Independent review of `runtime.offAddr.addr`

**Verdict: FAITHFUL**

Evidence SHA-256: `82905a93fb302e4f0d7e2dd9c52d1657ddc9c0e4a0d7ff84fa68600e1a06a20e`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:165–167`. Returns the original raw virtual address word intact. The top-bit literal check rejects dropping high bits.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/runtime/address-range` matched all 60,512 rows using seeds 17, 2718 and 65537. Nine independent literal native cases and fifteen Lean cases rejected fifteen alternatives on darwin/arm64. The control also includes native literals around the pinned amd64 cut and compares its offset with the runtime constant when run on amd64. [Independent control](../../../difftest/runtime/address-range/review/main.go)
