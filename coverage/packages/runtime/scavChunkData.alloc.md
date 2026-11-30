# Independent review of `runtime.scavChunkData.alloc`

**Verdict: FAITHFUL**

Evidence SHA-256: `931546c8a0e69cc341ebf31ba5285c11edf1333873a26bb95896a736e6dce017`

Allocation to exactly 512 clears only the free bit, even with arbitrary other flags. A wrapped generation updates last occupancy from the pre-update count. The independent subprocess rejects allocation beyond 512.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,472 rows, including 1,472 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent rows include two fatal subprocesses and reject ten altered observations.
