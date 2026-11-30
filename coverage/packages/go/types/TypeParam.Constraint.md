# Independent review of `go/types.TypeParam.Constraint`

**Verdict: FAITHFUL**

Evidence SHA-256: `f5017f3a894e412fffbd2738f67a778d7b243fcbdd794bd3a9022924f69a3b75`

The getter returns the stored constraint, including a created wrapper for a concrete embedding. The fixed cases distinguish an implicit wrapper from the original concrete type.

I independently replayed the exhaustive pool of 1,470 constructed rows on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Six fixed Go and Lean fixtures distinguished ten altered observations.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/typeparam-state/review/main.go`.
