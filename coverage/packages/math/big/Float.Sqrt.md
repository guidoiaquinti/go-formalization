# Independent review of `math/big.Float.Sqrt`

**Verdict: FAITHFUL**

Evidence SHA-256: `ab5e44068db07cc4944cb40aca33bcbafeb9b531cc149cd4f9bf532dcbaa9b6c`

Pinned finite Sqrt inherits operand rounding mode via MantExp despite the receiver-mode language in the doc comment. Distinct receiver controls use p=2 and opposite source and destination modes and confirm different exact results. Signed zero, signed infinity, the signed finite panic, precision inheritance, one negative exponent and exact receiver alias are checked directly.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 73,686 rows, including 13,686 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Fourteen independent literal Go and Lean observations rejected fourteen altered results.
