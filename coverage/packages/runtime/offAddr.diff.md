# Independent review of `runtime.offAddr.diff`

**Verdict: FAITHFUL**

Evidence SHA-256: `79e2ce5f9e45f3f7fad8987f29a163866259b39df480dd9c1d99550fed959c12`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:141–143`. Returns the first raw word minus the second. The lower-first witness rejects an absolute distance or reversed subtraction.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/runtime/address-range` matched all 60,512 rows using seeds 17, 2718 and 65537. Nine independent literal native cases and fifteen Lean cases rejected fifteen alternatives on darwin/arm64. The control also includes native literals around the pinned amd64 cut and compares its offset with the runtime constant when run on amd64. [Independent control](../../../difftest/runtime/address-range/review/main.go)
