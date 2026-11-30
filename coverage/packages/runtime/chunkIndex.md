# Independent review of `runtime.chunkIndex`

**Verdict: FAITHFUL**

Evidence SHA-256: `a12b52b012b7222a82b92eb8949b4f6baad4fcec243cc11014491d73c88a48e7`

The quotient changes from zero to one at 4 MiB, independently of the supplied index argument.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,168 rows, including 168 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Six direct darwin/arm64 observations and eleven Lean observations across both offset profiles rejected thirteen altered observations. The nonzero amd64 offset was checked in Lean and pinned source without a native amd64 run.
