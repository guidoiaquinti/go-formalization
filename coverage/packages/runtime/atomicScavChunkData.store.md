# Independent review of `runtime.atomicScavChunkData.store`

**Verdict: FAITHFUL**

Evidence SHA-256: `df6ed91b4a4504c2777e9e505179134d3ece134e7493e27ffaacb9c42c6cefdd`

Sequential native atomic store uses the packed word, including the source high flag bit interaction, and is checked by direct raw load.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,472 rows, including 1,472 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent rows include two fatal subprocesses and reject ten altered observations.
