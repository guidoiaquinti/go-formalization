# Independent review of `math/big.Float.scan`

**Verdict: FAITHFUL**

Evidence SHA-256: `ff94a69573de2442e18a75b15d45780e30042c3992b6738942ecb11443f0c118`

The private scanner distinguishes EOF, no mantissa digits, invalid exponent separators and missing exponent digits. Literal cases check inferred prefixes versus fixed radix, pending invalid bytes and punctuation, signed finite rounding, a zero mantissa bypassing the binary exponent bound, and exact overflow in both directions. Only the returned value and remaining bytes are modeled after errors. The native overlay checks successful receiver identity.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 69,360 rows, including 9,360 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Thirteen independent Go and Lean literals rejected thirteen altered observations.
