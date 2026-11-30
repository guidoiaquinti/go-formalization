# Independent review of `go/types.allString`

**Verdict: FAITHFUL**

Evidence SHA-256: `d14a9df94be4b4c7d4de2ad67c5e1d99c4ab3bb1d5a4d71453a9cc8e1c58f7b1`

Uses allBasic with the String basic flags. The declaration-specific fixed fixture rejects a mutation that accepts any ordered basic term.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 99,328 exhaustive finite type-view, term-set and BasicInfo fixtures. Ten fixed reviewer fixtures rejected ten altered observations. The Lean inputs project alias resolution, Underlying and term-set normalization.
