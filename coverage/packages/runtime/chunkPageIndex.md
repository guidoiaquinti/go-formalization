# Independent review of `runtime.chunkPageIndex`

**Verdict: FAITHFUL**

Evidence SHA-256: `114bcd9f4a91c49b800345d02cecb0965d72110cd20a6e1d187ae05af1643021`

The final page of a chunk is 511. The next chunk starts at page zero, and 8 KiB in a chunk is page one.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,168 rows, including 168 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Six direct darwin/arm64 observations and eleven Lean observations across both offset profiles rejected thirteen altered observations. The nonzero amd64 offset was checked in Lean and pinned source without a native amd64 run.
