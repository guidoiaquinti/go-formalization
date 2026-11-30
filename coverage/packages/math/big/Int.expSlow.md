# Independent review of `math/big.Int.expSlow`

**Verdict: FAITHFUL**

Evidence SHA-256: `65da11c70655f2173c3f8bb331d0b97f64bfa95df41b94931789786d3ba5cd6d`

The slow wrapper preserves the same observed arithmetic and uses the same early nil-result path for a missing inverse, including with a nil receiver. A negative exponent with nil modulus returns one when the receiver is present.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 63,600 rows, including 3,600 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Twelve fixed literal cases rejected twelve altered observations. Both slow settings and all modeled entry points are compared for each row. The independent modular inverse comparison confirms the observed discrepancy.
