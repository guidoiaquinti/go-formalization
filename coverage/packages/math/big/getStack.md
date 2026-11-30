# Independent review of `math/big.getStack`

**Verdict: FAITHFUL**

Evidence SHA-256: `79d53954c1c0002adc6d882390230a13deeccd8d2f120856bd92b2b51da54949`

Two calls return distinct wrappers with no installed backing. The fixed receipt rejects eager inner allocation.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 62,200 rows, including 2,200 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Four fixed Lean fixtures rejected ten altered observations. Ten direct Go probes checked exact pointer or slice properties in the isolated serial pool fixture.
