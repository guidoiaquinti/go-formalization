# Independent review of `runtime.atomicHeadTailIndex.reset`

**Verdict: FAITHFUL**

Evidence SHA-256: `b6508354ae17f6474e844c6c618401016b9e744f4aad51d0c6025f49ef3d2806`

The control starts with both halves nonzero and observes the stored all-zero word after reset.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 60,288 receipts per declaration using seeds 17, 2718 and 65537. Three fixed controls rejected eleven altered observations. The modeled atomic observations are sequential. The scoped axiom audit found only permitted dependencies.
