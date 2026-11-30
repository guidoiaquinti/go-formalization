# Independent review of `runtime.float64bits`

**Verdict: FAITHFUL**

Evidence SHA-256: `0ca244baaa292de5a4a1f03c0ded19445398513a66196ca40d4e63f94640fda1`

The reinterpretation reads the original IEEE binary64 storage word. The negative-zero case rejects numeric conversion that discards its sign, and the signaling NaN cases retain payload and signaling bits.

The targeted Go 1.27.0 darwin/arm64 and Lean replay compared 60,400 pairs of storage words per declaration using seeds 17, 2718 and 65537. Five fixed Go and Lean controls rejected six altered observations. Arithmetic and byte order are outside the claim.
