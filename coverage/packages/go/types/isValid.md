# Independent review of `go/types.isValid`

**Verdict: FAITHFUL**

Evidence SHA-256: `13a544bc43d44c1020b4dcc28fd3601cb815376615c58f2223d8c2cbf3e817eb`

Rejects the exact predeclared Invalid type after unaliasing. The declaration-specific fixed fixtures reject mutations that uses Invalid kind instead of canonical identity or compares alias pointer before resolution.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
