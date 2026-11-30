# Independent review of `math/big.stackInner.restore`

**Verdict: FAITHFUL**

Evidence SHA-256: `75e0e3124ca744d600b63a0eefbecaec62e8c908ec3110815436a18128459a3c`

Restoring mark four shrinks the active length while preserving capacity, pointer and an inactive word at index seven.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 62,200 rows, including 2,200 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Four fixed Lean fixtures rejected ten altered observations. Ten direct Go probes checked exact pointer or slice properties in the isolated serial pool fixture.
