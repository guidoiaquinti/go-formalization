# Independent review of `go/types.isTyped`

**Verdict: FAITHFUL**

Evidence SHA-256: `63e4ca59164b3b15dde7cb70aede37b18d76ee26321f07bec0b2a777e333a90d`

Returns false only for a direct nonnil Basic with the IsUntyped bit. The declaration-specific fixed fixture rejects a mutation that uses Underlying to find direct Basic flags.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
