# Independent review of `go/types.allUnsigned`

**Verdict: FAITHFUL**

Evidence SHA-256: `bd246b80d56eab689226826c09bb930adacaeb6fc11757818d308e5b813abc1d`

Uses allBasic with the Unsigned basic flags. The declaration-specific fixed fixture rejects a mutation that treats any integer flag as unsigned.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 99,328 exhaustive finite type-view, term-set and BasicInfo fixtures. Ten fixed reviewer fixtures rejected ten altered observations. The Lean inputs project alias resolution, Underlying and term-set normalization.
