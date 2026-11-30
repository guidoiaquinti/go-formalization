# Independent review of `runtime.findBitRange64`

**Verdict: FAITHFUL**

Evidence SHA-256: `9c19325ec4681e92654f8fcbaa927fedc3fc32fb5244eb66c7ac174c47a07403`

An input with all bits set gives zero for the oversized request 128 because the last shift is masked to zero. Request 129 gives 64. The direct control also checks a nontrivial ordinary run and a sparse failure.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,480 rows, including 480 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independent native and Lean literal rows rejected nine altered observations. The direct short and long entry points are exercised only for their positive caller ranges.
