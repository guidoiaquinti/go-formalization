# Independent review of `go/types.hasName`

**Verdict: FAITHFUL**

Evidence SHA-256: `eaadcc4e9a966c705fc16b3870fa8bcd75ca777600c2aa815a36235fd417d8e4`

Recognizes an unaliased Basic, Named or TypeParam dynamic tag. The declaration-specific fixed fixture rejects a mutation that omits Basic.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
