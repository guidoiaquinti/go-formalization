# Independent review of `runtime.pallocBits.findLargeN`

**Verdict: FAITHFUL**

Evidence SHA-256: `f3eb74631b8e3f2682b8c4e1def64ffef0dd7e531574f58688912418c25db4b8`

The source carries a trailing run across words and resets it on allocation. A start of 65 rounds down, yields first-free hint 64, and selects the distinct long-run start 129. An exact 64-page run fails a 65-page request.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,480 rows, including 480 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independent native and Lean literal rows rejected nine altered observations. The direct short and long entry points are exercised only for their positive caller ranges.
