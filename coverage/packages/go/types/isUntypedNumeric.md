# Independent review of `go/types.isUntypedNumeric`

**Verdict: FAITHFUL**

Evidence SHA-256: `5f6aa1410030824215003a9343f40989b168255c2086134c64a45321a004a109`

Requires a direct nonnil Basic with IsUntyped and at least one numeric class bit. The declaration-specific fixed fixture rejects a mutation that admits untyped strings.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
