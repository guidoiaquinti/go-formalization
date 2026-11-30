# Independent review of `runtime.abs`

**Verdict: FAITHFUL**

Evidence SHA-256: `fba16af90da0c410dfd598f23b8a61c35704587bb28805a031650119ddb9dca0`

The source clears just the sign bit. The negative signaling NaN rejects both conditional negation that leaves its sign intact and canonicalization that changes its payload.

The targeted Go 1.27.0 darwin/arm64 and Lean replay compared 60,400 pairs of storage words per declaration using seeds 17, 2718 and 65537. Five fixed Go and Lean controls rejected six altered observations. Arithmetic and byte order are outside the claim.
