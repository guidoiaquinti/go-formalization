# Independent review of `go/types.allInteger`

**Verdict: FAITHFUL**

Evidence SHA-256: `c7726acd9af0c9720455fb035bd499ae3a998b25f3848286d919908228202962`

Uses allBasic with the Integer basic flags. The declaration-specific fixed fixture rejects a mutation that accepts float terms as integers.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 99,328 exhaustive finite type-view, term-set and BasicInfo fixtures. Ten fixed reviewer fixtures rejected ten altered observations. The Lean inputs project alias resolution, Underlying and term-set normalization.
