# Independent review of `math/big.stackInner.save`

**Verdict: FAITHFUL**

Evidence SHA-256: `df3c8827f61637ebf7f5ed3419f2e54cca706aff45de5980008e9c4beb4fe557`

The saved mark is the active length, which the native control distinguishes from capacity eight.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 62,200 rows, including 2,200 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Four fixed Lean fixtures rejected ten altered observations. Ten direct Go probes checked exact pointer or slice properties in the isolated serial pool fixture.
