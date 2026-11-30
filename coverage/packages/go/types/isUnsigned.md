# Independent review of `go/types.isUnsigned`

**Verdict: FAITHFUL**

Evidence SHA-256: `2f045b266e0574fddc42611ec27838f376854961111e1eac79d86215e7688809`

Reports whether the underlying nonnil Basic has any of the Unsigned flag bits. The declaration-specific fixed fixture rejects a mutation that accepts signed integers.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
