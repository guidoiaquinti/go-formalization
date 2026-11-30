# Independent review of `runtime.pallocBits.findSmallN`

**Verdict: FAITHFUL**

Evidence SHA-256: `4ed227250d4b8bb2d8d04337755d50d49ffafab32f5f39d9538f3c1b928853b6`

The source first tries a joined boundary run and then searches the current word. A seven-page crossing at 61 precedes the next word-internal success. A 64-page crossing at 32 succeeds and the native failed search keeps the first free index as its hint.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,480 rows, including 480 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independent native and Lean literal rows rejected nine altered observations. The direct short and long entry points are exercised only for their positive caller ranges.
