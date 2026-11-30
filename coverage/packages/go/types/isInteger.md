# Independent review of `go/types.isInteger`

**Verdict: FAITHFUL**

Evidence SHA-256: `d77911f6cfabd3dcbf10f9ce21e6f1bc743f4783adf171ba2da7205936a87109`

Reports whether the underlying nonnil Basic has any of the Integer flag bits. The declaration-specific fixed fixture rejects a mutation that uses unsigned bit.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
