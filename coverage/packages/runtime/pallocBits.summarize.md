# Independent review of `runtime.pallocBits.summarize`

**Verdict: FAITHFUL**

Evidence SHA-256: `2b00d948b5a2f1d4897c3a1ca61a9adcd758266e0d8339250c88212429ead789`

Bit positions are traversed low to high in each word. The literal 512-page fixtures distinguish a completely free chunk, a completely allocated chunk, and separate prefix, maximum and suffix counts.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,480 rows, including 480 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independent native and Lean literal rows rejected nine altered observations. The direct short and long entry points are exercised only for their positive caller ranges.
