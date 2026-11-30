# Independent review of `go/types.isNonTypeParamInterface`

**Verdict: FAITHFUL**

Evidence SHA-256: `36d577f170915d4df4140ae96fef3aa2dfb20f98e68ed62536c28347790c8eeb`

Excludes type parameters before invoking the underlying Interface predicate. The declaration-specific fixed fixture rejects a mutation that calls Underlying before type parameter guard.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
