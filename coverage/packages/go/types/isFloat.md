# Independent review of `go/types.isFloat`

**Verdict: FAITHFUL**

Evidence SHA-256: `f52189d61905cec722b6cc4d96591174dc9e847074d481dc628828b3505a1145`

Reports whether the underlying nonnil Basic has any of the Float flag bits. The declaration-specific fixed fixture rejects a mutation that uses complex bit.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
