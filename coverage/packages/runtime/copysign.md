# Independent review of `runtime.copysign`

**Verdict: FAITHFUL**

Evidence SHA-256: `7ce30f1f1b35fe98e8aaa48e2fd0d81b5cc28583784c395a9313b2317a93916a`

The source takes the sign storage bit from its second input, including a negative NaN or negative zero. The fixtures reject a numeric negativity test and check that sign transfer does not canonicalize the first operand.

The targeted Go 1.27.0 darwin/arm64 and Lean replay compared 60,400 pairs of storage words per declaration using seeds 17, 2718 and 65537. Five fixed Go and Lean controls rejected six altered observations. Arithmetic and byte order are outside the claim.
