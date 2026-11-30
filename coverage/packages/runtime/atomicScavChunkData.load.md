# Independent review of `runtime.atomicScavChunkData.load`

**Verdict: FAITHFUL**

Evidence SHA-256: `a4f5c29111ed2611de250dab134d388edb89baaa23e76660d6ce33e91c0dc840`

Sequential native atomic load decodes a raw word, including high generation and unrelated low payload; concurrent ordering is outside scope.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,472 rows, including 1,472 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent rows include two fatal subprocesses and reject ten altered observations.
