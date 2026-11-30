# Independent review of `runtime.headTailIndex.head`

**Verdict: FAITHFUL**

Evidence SHA-256: `591059dfb6d97ea960956b94e3715a282e21e3af65592da473f5374eaebaadee`

The high half of the stored word is returned as an unsigned 32-bit value, including the all-ones head.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 60,288 receipts per declaration using seeds 17, 2718 and 65537. Three fixed controls rejected eleven altered observations. The modeled atomic observations are sequential. The scoped axiom audit found only permitted dependencies.
