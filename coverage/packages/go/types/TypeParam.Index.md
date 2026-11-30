# Independent review of `go/types.TypeParam.Index`

**Verdict: FAITHFUL**

Evidence SHA-256: `4f963655d8fc3dd6993597e30c98cf385de581858a4ec5cb5726a6d0a1a57801`

The getter returns the stored index. Fixed cases observe minus one at construction and a changed index after binding.

I independently replayed the exhaustive pool of 1,470 constructed rows on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Six fixed Go and Lean fixtures distinguished ten altered observations.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/typeparam-state/review/main.go`.
