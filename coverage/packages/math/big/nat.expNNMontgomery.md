# Independent review of `math/big.nat.expNNMontgomery`

**Verdict: FAITHFUL**

Evidence SHA-256: `9c184d576bcdaf906dcf1a11e06783f3e44e1d4ae68d685f3dfd34dc794f8bd1`

Direct odd-modulus fixtures check exponent zero and a three-word exponent with a base longer than the two-word modulus. The latter exercises reduction before conversion to Montgomery form, followed by the fixed-width scan and canonical residue conversion. The scope observes the numeric result with a disjoint destination.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,992 rows, including 992 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Eleven independent literal Go and Lean observations rejected eleven altered results.
