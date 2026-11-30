# Independent review of `runtime.arenaBase`

**Verdict: FAITHFUL**

Evidence SHA-256: `62cd2e8fe699e8819a5ffe171302059a04fc480aba6ca0f5ff5240249df31cd9`

The 64 MiB multiplication wraps at the address word width.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,168 rows, including 168 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Six direct darwin/arm64 observations and eleven Lean observations across both offset profiles rejected thirteen altered observations. The nonzero amd64 offset was checked in Lean and pinned source without a native amd64 run.
