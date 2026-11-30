# Independent review of `runtime.chunkIdx.l1`

**Verdict: FAITHFUL**

Evidence SHA-256: `b3c595587b3e3dbc02771efc47a26ee5b6deaf3b2e10d99325a21c77bc996c9c`

All high bits survive the shift by 13, including bits above the ordinary heap profile range.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,168 rows, including 168 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Six direct darwin/arm64 observations and eleven Lean observations across both offset profiles rejected thirteen altered observations. The nonzero amd64 offset was checked in Lean and pinned source without a native amd64 run.
