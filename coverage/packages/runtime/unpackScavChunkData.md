# Independent review of `runtime.unpackScavChunkData`

**Verdict: FAITHFUL**

Evidence SHA-256: `0163b2b165fdb9c7bf00505cb3728ff353f58a48cbd443be60a5e8bd60646e86`

The all-ones word decodes to counts 65535 and 1023, generation 4294967295 and flags 63. Distinct mixed fields catch an offset or mask error.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,472 rows, including 1,472 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent rows include two fatal subprocesses and reject ten altered observations.
