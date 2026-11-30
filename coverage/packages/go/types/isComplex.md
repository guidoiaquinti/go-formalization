# Independent review of `go/types.isComplex`

**Verdict: FAITHFUL**

Evidence SHA-256: `05d1cf3ba0aad97404832a611bd5cc6ba3085547d2e8f3f50f4e4af0667e5c49`

Reports whether the underlying nonnil Basic has any of the Complex flag bits. The declaration-specific fixed fixture rejects a mutation that uses float bit.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
