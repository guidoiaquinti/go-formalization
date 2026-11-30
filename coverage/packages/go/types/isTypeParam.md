# Independent review of `go/types.isTypeParam`

**Verdict: FAITHFUL**

Evidence SHA-256: `55569fa88c177b4374e16831bd0cdc4db3ed024c7e543eaa4e333f741ce79c5c`

Detects the TypeParam dynamic tag after unaliasing, including a typed nil pointer. The declaration-specific fixed fixture rejects a mutation that fails to resolve alias.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
