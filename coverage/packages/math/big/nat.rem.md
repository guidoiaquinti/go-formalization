# Independent review of `math/big.nat.rem`

**Verdict: FAITHFUL**

Evidence SHA-256: `d804b26b482850cf7aac9208bd611c7b0cc2fb76e40808574494696d53927ba3`

Forward division returns the remainder and discards the quotient. The deferred restoration is installed before quotient allocation and survives a zero-divisor panic. Discarding a destination that aliases the dividend keeps both the dividend words and the returned backing storage independent on the tested nonzero-remainder path.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 61,452 rows, including 1,452 boundaries and 60,000 seeded rows at 17, 2718 and 65537. Three fixed observations exercised exact dividend alias, one- and two-word division, and a zero-divisor panic with live scratch. They rejected five executable mutations covering quotient substitution, alias reuse, omitted restoration on return or panic, and silent division by zero. The Lean model projects division to its arithmetic result and observes the scratch mark.
