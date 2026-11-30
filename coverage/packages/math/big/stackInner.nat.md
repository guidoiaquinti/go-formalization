# Independent review of `math/big.stackInner.nat`

**Verdict: FAITHFUL**

Evidence SHA-256: `63b2cd366b1a478641c06a9ff705539b7561d1295e092173027d8230075845b6`

At offset four a two-word request rounds the top to eight, returns precisely two accessible words with capacity two, and marks the first returned word while preserving the second and inactive slots.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 62,200 rows, including 2,200 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Four fixed Lean fixtures rejected ten altered observations. Ten direct Go probes checked exact pointer or slice properties in the isolated serial pool fixture.
