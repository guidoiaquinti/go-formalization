# Independent review of `runtime.pageCache.empty`

**Verdict: FAITHFUL**

Evidence SHA-256: `2b34650a4820e6ce729f921cd5f2eafce5ab86e3073d088698dff9573495a6f2`

A nonzero scavenge bitmap does not affect emptiness when the free bitmap is zero. A lone highest free bit reports nonempty.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,296 rows, including 1,296 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independent native and Lean literal rows passed and rejected nine altered observations.
