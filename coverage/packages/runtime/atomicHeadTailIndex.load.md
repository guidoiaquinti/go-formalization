# Independent review of `runtime.atomicHeadTailIndex.load`

**Verdict: FAITHFUL**

Evidence SHA-256: `368e797d27ff391eaf83d2e3f3fd24fca3bc86f634481866a8de09c10e35531d`

The direct overlay checks both halves of a nonzero stored word. Returning only the low half fails the control.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 60,288 receipts per declaration using seeds 17, 2718 and 65537. Three fixed controls rejected eleven altered observations. The modeled atomic observations are sequential. The scoped axiom audit found only permitted dependencies.
