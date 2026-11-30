# Independent review of `go/types.isBasic`

**Verdict: FAITHFUL**

Evidence SHA-256: `9208413c76a80f40d64f0b5e44bada4062f30b202eb216c3b3e5edc1ba7f43c1`

Tests whether any requested BasicInfo bit is present on a nonnil underlying Basic. The declaration-specific fixed fixture rejects a mutation that requires all requested flags.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
