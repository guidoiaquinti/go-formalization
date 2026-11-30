# Independent review of `runtime.scavChunkData.pack`

**Verdict: FAITHFUL**

Evidence SHA-256: `c571348469e0610458e78fa795e264190e71ad7269c30765bd4a0b8a5600a68c`

Counts occupy the low 16- and 10-bit windows. Packing preserves the source OR behavior for arbitrary flag bytes: flag 64 contributes to the low generation bits.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,472 rows, including 1,472 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent rows include two fatal subprocesses and reject ten altered observations.
