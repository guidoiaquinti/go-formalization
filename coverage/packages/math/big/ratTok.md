# Independent review of `math/big.ratTok`

**Verdict: FAITHFUL**

Evidence SHA-256: `c6ebb7cb6618e2ad8071efd8970b79e94e25639fb11b08b0c70989b46599a3fc`

The predicate admits the exact ASCII punctuation, decimal digits, and E/e whitelist. A complete ASCII truth table plus non-ASCII and out-of-range examples rejects adding the comma, a binary exponent marker, or Unicode digit equivalence.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,657 rows, including 1,657 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven literal scanner fixtures and 130 rune fixtures rejected 137 altered observations on the scoped pinned Go and Lean comparison.
