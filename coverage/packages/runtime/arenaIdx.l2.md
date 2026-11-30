# Independent review of `runtime.arenaIdx.l2`

**Verdict: FAITHFUL**

Evidence SHA-256: `43c3fd0d65c3eb07101a50639442a4c40fe8db79d42c5341b451d20c4f25f0f7`

The one-level arena layout returns the full index, including high bits outside the ordinary arena range.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,168 rows, including 168 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Six direct darwin/arm64 observations and eleven Lean observations across both offset profiles rejected thirteen altered observations. The nonzero amd64 offset was checked in Lean and pinned source without a native amd64 run.
