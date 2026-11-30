# Independent review of `go/types.allBoolean`

**Verdict: FAITHFUL**

Evidence SHA-256: `ee56027ffa235efaab188ef2fb9d0eb5db213d66d77bc89925154c55917f7957`

Uses allBasic with the Boolean basic flags. The declaration-specific fixed fixture rejects a mutation that accepts a mixed boolean or integer constraint.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 99,328 exhaustive finite type-view, term-set and BasicInfo fixtures. Ten fixed reviewer fixtures rejected ten altered observations. The Lean inputs project alias resolution, Underlying and term-set normalization.
