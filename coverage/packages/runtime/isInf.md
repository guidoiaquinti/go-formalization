# Independent review of `runtime.isInf`

**Verdict: FAITHFUL**

Evidence SHA-256: `b67c73bcbef8af61f2cb34131f25e533e51ada8afc7268173407bdd32bc06073`

The conjunction excludes both the finite inputs and NaNs. The controls reject reporting only positive infinity and interpreting a negative quiet NaN as infinity.

The targeted Go 1.27.0 darwin/arm64 and Lean replay compared 80,480 binary64 storage words per declaration using seeds 17, 2718 and 65537. Seven fixed Go and Lean controls rejected seven altered observations. General floating subtraction, NaN payload propagation, and hardware exception flags are outside the claim.
