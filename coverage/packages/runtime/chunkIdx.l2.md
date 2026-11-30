# Independent review of `runtime.chunkIdx.l2`

**Verdict: FAITHFUL**

Evidence SHA-256: `7c62ebcc3f8afe64b52438686d1f94cdaf58a2ec638b7d43274fcc931fec45bf`

Crossing the 13-bit boundary rolls the low index from 8191 to zero.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,168 rows, including 168 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Six direct darwin/arm64 observations and eleven Lean observations across both offset profiles rejected thirteen altered observations. The nonzero amd64 offset was checked in Lean and pinned source without a native amd64 run.
