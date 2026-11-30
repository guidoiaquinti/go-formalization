# Independent review of `runtime.mspan.nextFreeIndex`

**Verdict: FAITHFUL**

Evidence SHA-256: `feb5df0289f45d0b37385421ab2b48f4895ff3bcb268f8bb1b516f18417ab0c8`

Independent literals distinguish an already exhausted span from advancing to exhausted, preserving the current cache on out-of-range results. Consuming bit 63 advances the stored index to 64 and refills only when more objects remain. Other rows skip one and two empty cache words, check shifted residual cache, exhaust a full 1,024-object span, and verify exact fatal status and diagnostic in a subprocess.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,781 rows, including 781 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent literal native and Lean rows rejected ten altered state receipts.
