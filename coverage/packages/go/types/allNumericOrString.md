# Independent review of `go/types.allNumericOrString`

**Verdict: FAITHFUL**

Evidence SHA-256: `803c06af7649544e9c927d9272542224a0e5f400d9efe848d893368046a4ff91`

Uses allBasic with the Integer, Float, Complex or String basic flags. The declaration-specific fixed fixture rejects a mutation that excludes the string term from a parsed union.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 99,328 exhaustive finite type-view, term-set and BasicInfo fixtures. Ten fixed reviewer fixtures rejected ten altered observations. The Lean inputs project alias resolution, Underlying and term-set normalization.
