# Independent review of `runtime.pallocBits.find1`

**Verdict: FAITHFUL**

Evidence SHA-256: `a9519d88494c78b105472a275b317ef60478747f295350b18873c111c5979cc2`

An unaligned request at 63 searches from the beginning of that word and finds index 4. A start beyond the chunk gives the unsigned sentinel.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,480 rows, including 480 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independent native and Lean literal rows rejected nine altered observations. The direct short and long entry points are exercised only for their positive caller ranges.
