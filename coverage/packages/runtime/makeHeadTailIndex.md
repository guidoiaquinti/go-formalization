# Independent review of `runtime.makeHeadTailIndex`

**Verdict: FAITHFUL**

Evidence SHA-256: `f9f91d38fc778d98d76af78b3ad2fe8967d6be4ad1f6a8d2a75818f43b1abc1a`

Packing places head in the high half and tail in the low half. The fixture using head 1 and tail 2 rejects reversing them.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 60,288 receipts per declaration using seeds 17, 2718 and 65537. Three fixed controls rejected eleven altered observations. The modeled atomic observations are sequential. The scoped axiom audit found only permitted dependencies.
