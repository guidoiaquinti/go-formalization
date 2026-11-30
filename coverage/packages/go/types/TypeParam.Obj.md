# Independent review of `go/types.TypeParam.Obj`

**Verdict: FAITHFUL**

Evidence SHA-256: `85461b18cef6296f76635f47535dd6e33e205c7aff790d25134a46e09c505b2a`

The getter returns the original TypeName identity. The prelinked fixture distinguishes that identity from the TypeName’s linked type.

I independently replayed the exhaustive pool of 1,470 constructed rows on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Six fixed Go and Lean fixtures distinguished ten altered observations.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/typeparam-state/review/main.go`.
