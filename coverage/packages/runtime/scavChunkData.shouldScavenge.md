# Independent review of `runtime.scavChunkData.shouldScavenge`

**Verdict: FAITHFUL**

Evidence SHA-256: `94e93d4a3505d92d4fd54b60bc1e0a4146f6e1e509fa626e6cdcfb0434053f0b`

An empty flag overrides force. In the current generation a prior count of 496 prevents scavenging for current count 495; the same numeric inputs in a different generation remain eligible. Force overrides high occupancy only when nonempty.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,472 rows, including 1,472 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent rows include two fatal subprocesses and reject ten altered observations.
