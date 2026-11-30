# Independent review of `go/types.isNumeric`

**Verdict: FAITHFUL**

Evidence SHA-256: `9d9c66b30d0ea73e210392fec0a0cff012fc0306ed6e75bfc8d6db1e14f0d191`

Reports whether the underlying nonnil Basic has any of the Integer, Float or Complex flag bits. The declaration-specific fixed fixture rejects a mutation that omits complex bit.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
