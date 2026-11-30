# Independent review of `go/types.isTypeLit`

**Verdict: FAITHFUL**

Evidence SHA-256: `eb90e1e8e04ebcc8991b44c351e8cf58a336721ba2b2b56c8ab9218531ae77f0`

Rejects unaliased Named and TypeParam tags. The declaration-specific fixed fixture rejects a mutation that admits aliased type parameters.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
