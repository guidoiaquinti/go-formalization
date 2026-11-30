# Independent review of `runtime.chunkBase`

**Verdict: FAITHFUL**

Evidence SHA-256: `3f3f0976653c7081d85e16b3a6a11578431f0f87b4f54df340686d01fe402396`

On the zero-offset profile a chunk index just above the 64-bit address wrap returns 4 MiB. The nonzero-profile fixture adds the offset after multiplication.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,168 rows, including 168 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Six direct darwin/arm64 observations and eleven Lean observations across both offset profiles rejected thirteen altered observations. The nonzero amd64 offset was checked in Lean and pinned source without a native amd64 run.
