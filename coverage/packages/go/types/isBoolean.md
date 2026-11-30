# Independent review of `go/types.isBoolean`

**Verdict: FAITHFUL**

Evidence SHA-256: `c4c2ea1567cc74dbfe0dfc3421994bccfbd9b5ca23740cb2ad0ffccfba6c3910`

Reports whether the underlying nonnil Basic has any of the Boolean flag bits. The declaration-specific fixed fixture rejects a mutation that uses integer bit.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
