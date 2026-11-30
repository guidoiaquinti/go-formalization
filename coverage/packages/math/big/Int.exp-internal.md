# Independent review of `math/big.Int.exp`

**Verdict: FAITHFUL**

Evidence SHA-256: `265fcd57eb762cbbe98ec101d00ddba2abdcc50ea14c77a3941deb89ee135cbc`

Both slow selections produce the same observed values. The fixed odd negative-base inverse triggers the existing sign discrepancy, whereas an even exponent does not. Aliased modulus and failed inversion probes verify the expected ownership and preserved operands.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 63,600 rows, including 3,600 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Twelve fixed literal cases rejected twelve altered observations. Both slow settings and all modeled entry points are compared for each row. The independent modular inverse comparison confirms the observed discrepancy.
