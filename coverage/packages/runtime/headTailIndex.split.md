# Independent review of `runtime.headTailIndex.split`

**Verdict: FAITHFUL**

Evidence SHA-256: `f345ceac4000194ba781ae6ea9eabec8cac2d1814e1da5bd6f0902259a047178`

The ordered pair is high half followed by low half. A mixed word rejects a swapped pair.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 60,288 receipts per declaration using seeds 17, 2718 and 65537. Three fixed controls rejected eleven altered observations. The modeled atomic observations are sequential. The scoped axiom audit found only permitted dependencies.
