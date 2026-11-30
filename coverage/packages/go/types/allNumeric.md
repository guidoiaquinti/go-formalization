# Independent review of `go/types.allNumeric`

**Verdict: FAITHFUL**

Evidence SHA-256: `2390b54f5cb314677c004170051829d78c134d45838982ed1c59910e5b6b0430`

Uses allBasic with the Integer, Float or Complex basic flags. The declaration-specific fixed fixture rejects a mutation that omits the complex flag.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 99,328 exhaustive finite type-view, term-set and BasicInfo fixtures. Ten fixed reviewer fixtures rejected ten altered observations. The Lean inputs project alias resolution, Underlying and term-set normalization.
