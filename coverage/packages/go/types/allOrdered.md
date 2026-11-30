# Independent review of `go/types.allOrdered`

**Verdict: FAITHFUL**

Evidence SHA-256: `b229fdc97be29ee95048c1eb1e4ac647d9744d3fba8c2322df8ffe37d40720ce`

Uses allBasic with the Integer, Float or String basic flags. The declaration-specific fixed fixture rejects a mutation that accepts complex terms.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 99,328 exhaustive finite type-view, term-set and BasicInfo fixtures. Ten fixed reviewer fixtures rejected ten altered observations. The Lean inputs project alias resolution, Underlying and term-set normalization.
