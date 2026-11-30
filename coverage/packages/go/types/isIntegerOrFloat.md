# Independent review of `go/types.isIntegerOrFloat`

**Verdict: FAITHFUL**

Evidence SHA-256: `2caadd2039ad74c7ec688d97f0a31d5c4ed9e5f36f07377d95113bf0c55875aa`

Reports whether the underlying nonnil Basic has any of the Integer or Float flag bits. The declaration-specific fixed fixture rejects a mutation that includes complex bit.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
