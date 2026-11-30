# Independent review of `runtime.isNaN`

**Verdict: FAITHFUL**

Evidence SHA-256: `4bf4e723c1cced255cf23ed6bd373c1ecc9372995ec8cb3b77f7492692b06fd4`

Self-comparison is unequal exactly for a NaN. The fixed controls distinguish positive infinity from a signaling NaN with a nonzero payload and a clear quiet bit. The proof reuses the pinned math.IsNaN classification theorem.

The targeted Go 1.27.0 darwin/arm64 and Lean replay compared 80,480 binary64 storage words per declaration using seeds 17, 2718 and 65537. Seven fixed Go and Lean controls rejected seven altered observations. General floating subtraction, NaN payload propagation, and hardware exception flags are outside the claim.
