# Independent review of `runtime.isFinite`

**Verdict: FAITHFUL**

Evidence SHA-256: `5bfa2b9682f107f9fdf03d198974256ae2321ed2f42133169cc32034f3f18afa`

Self-subtraction of a finite value gives zero, while the self-subtraction of either infinity or NaN classifies as NaN. The controls reject excluding either negative zero or subnormals, and reject treating negative infinity as finite.

The targeted Go 1.27.0 darwin/arm64 and Lean replay compared 80,480 binary64 storage words per declaration using seeds 17, 2718 and 65537. Seven fixed Go and Lean controls rejected seven altered observations. General floating subtraction, NaN payload propagation, and hardware exception flags are outside the claim.
