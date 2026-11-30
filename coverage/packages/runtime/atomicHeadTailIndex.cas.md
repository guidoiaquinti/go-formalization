# Independent review of `runtime.atomicHeadTailIndex.cas`

**Verdict: FAITHFUL**

Evidence SHA-256: `0a81ef59db0124f15e6ddc5f64f4682c887fbd4809585e23eda699db9d93f337`

The controls check success, a low-only mismatch and a high-only mismatch, with the exact packed word observed afterward.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 60,288 receipts per declaration using seeds 17, 2718 and 65537. Three fixed controls rejected eleven altered observations. The modeled atomic observations are sequential. The scoped axiom audit found only permitted dependencies.
