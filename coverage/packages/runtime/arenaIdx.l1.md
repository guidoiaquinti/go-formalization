# Independent review of `runtime.arenaIdx.l1`

**Verdict: FAITHFUL**

Evidence SHA-256: `765594d2832438750128b098098d30d15ae1d8ab10e94f35b185e23e3236ee89`

The one-level arena layout always returns zero even with all index bits set.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,168 rows, including 168 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Six direct darwin/arm64 observations and eleven Lean observations across both offset profiles rejected thirteen altered observations. The nonzero amd64 offset was checked in Lean and pinned source without a native amd64 run.
