# Independent review of `runtime.headTailIndex.tail`

**Verdict: FAITHFUL**

Evidence SHA-256: `5284c2419957a0b556d1326b72350f96531013661410e2ac479396e089404b25`

The low half of the stored word is returned independently of the high half. A nonzero mixed fixture rejects swapping halves.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 60,288 receipts per declaration using seeds 17, 2718 and 65537. Three fixed controls rejected eleven altered observations. The modeled atomic observations are sequential. The scoped axiom audit found only permitted dependencies.
