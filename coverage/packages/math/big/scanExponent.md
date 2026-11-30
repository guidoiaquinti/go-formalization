# Independent review of `math/big.scanExponent`

**Verdict: FAITHFUL**

Evidence SHA-256: `b53c49394301ff22f6a778b3ca872ed90694532de9e2240f345047f0a88a1090`

Range diagnostics take precedence over invalid separators after digits are collected, while a read fault returns immediately before either diagnostic. The fixed receipts check the base and cursor, read and unread counts when initial lookahead or end-of-exponent unread fails, and exact scanner fault identity.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,657 rows, including 1,657 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven literal scanner fixtures and 130 rune fixtures rejected 137 altered observations on the scoped pinned Go and Lean comparison.
