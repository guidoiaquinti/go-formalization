# Independent review of `math/big.stack.save`

**Verdict: FAITHFUL**

Evidence SHA-256: `88ce8cb8d6b8da67848ba94e5272eb061fc335ad53ab0b4bbc2723b837c7d7de`

The wrapper returns zero with no installed inner and the active mark of an installed inner.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 62,200 rows, including 2,200 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Four fixed Lean fixtures rejected ten altered observations. Ten direct Go probes checked exact pointer or slice properties in the isolated serial pool fixture.
