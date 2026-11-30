# Independent review of `runtime.pallocBits.find`

**Verdict: FAITHFUL**

Evidence SHA-256: `6ba4cef584f328ae7faa7af81f1f04947026c3aef79aab7d7371bc4b0f988b81`

The native dispatcher duplicates the result for one page, chooses short search through 64, and long search above 64. The failure case distinguishes the absent result from a non-absent first-free hint.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,480 rows, including 480 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independent native and Lean literal rows rejected nine altered observations. The direct short and long entry points are exercised only for their positive caller ranges.
