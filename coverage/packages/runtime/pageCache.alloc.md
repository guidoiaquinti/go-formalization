# Independent review of `runtime.pageCache.alloc`

**Verdict: FAITHFUL**

Evidence SHA-256: `ae77635e38e64fcede7ed7c4e14c0e50f492129f3e4ba5ef14feec335d6caaed`

Independent literals compare empty, single-page, general and failed allocations, including wrap to address zero with successful bitmap mutation. Single-page selection clears the scavenge bit only at the consumed page.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,296 rows, including 1,296 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independent native and Lean literal rows passed and rejected nine altered observations.
