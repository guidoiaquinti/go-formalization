# Independent review of `runtime.arenaIndex`

**Verdict: FAITHFUL**

Evidence SHA-256: `3ad73d5f64e02f6f6155e1061826b379713dc44f62ad21aba176d53ec3a22a62`

The first arena boundary is 64 MiB on arm64. The modeled amd64 case includes unsigned subtraction of its nonzero offset.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,168 rows, including 168 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Six direct darwin/arm64 observations and eleven Lean observations across both offset profiles rejected thirteen altered observations. The nonzero amd64 offset was checked in Lean and pinned source without a native amd64 run.
