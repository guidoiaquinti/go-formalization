# Independent review of `runtime.scavChunkFlags.setNonEmpty`

**Verdict: FAITHFUL**

Evidence SHA-256: `f24edbab91bb2791b8e27510499b9915bc809a2d0e76fb0551a6ebad8bf8a87b`

An arbitrary byte such as 64 keeps its existing high bit and becomes 65.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,472 rows, including 1,472 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent rows include two fatal subprocesses and reject ten altered observations.
