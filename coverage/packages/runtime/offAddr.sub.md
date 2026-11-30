# Independent review of `runtime.offAddr.sub`

**Verdict: FAITHFUL**

Evidence SHA-256: `dce174275dee1211a54bdc00a1153e795e4fa6204652440b46a9f325744aa33f`

Reviewed pinned Go 1.27.0 `src/runtime/mranges.go:135–137`. Subtracts the byte offset from the raw word. Zero minus one wraps to the maximum word.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/runtime/address-range` matched all 60,512 rows using seeds 17, 2718 and 65537. Nine independent literal native cases and fifteen Lean cases rejected fifteen alternatives on darwin/arm64. The control also includes native literals around the pinned amd64 cut and compares its offset with the runtime constant when run on amd64. [Independent control](../../../difftest/runtime/address-range/review/main.go)
