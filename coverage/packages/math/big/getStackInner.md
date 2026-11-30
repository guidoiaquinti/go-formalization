# Independent review of `math/big.getStackInner`

**Verdict: FAITHFUL**

Evidence SHA-256: `5bc3fdc77c91c8d13262779c1735bbb38dfd4da017ad15bb02d2ebe0b2221c8a`

A typed nil pool entry selects a fresh empty inner. With a matching populated entry the returned pointer equals the stored pointer.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 62,200 rows, including 2,200 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Four fixed Lean fixtures rejected ten altered observations. Ten direct Go probes checked exact pointer or slice properties in the isolated serial pool fixture.
