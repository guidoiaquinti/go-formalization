# Independent review of `runtime.scavChunkFlags.setEmpty`

**Verdict: FAITHFUL**

Evidence SHA-256: `da21de8c9e5e5d2ab6543698757f91604973e57273bf6f71642b85fc759ef973`

An arbitrary byte such as 255 keeps bits one through seven and becomes 254.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,472 rows, including 1,472 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent rows include two fatal subprocesses and reject ten altered observations.
