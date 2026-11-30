# Independent review of `runtime.scavChunkFlags.isEmpty`

**Verdict: FAITHFUL**

Evidence SHA-256: `c30bd1a2cd613c81c978a1115436cdd46581bb7d0bf9ca3d728f00516fa89591`

The low bit is the only free-state bit. Flag 64 remains empty, while 129 is nonempty.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,472 rows, including 1,472 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent rows include two fatal subprocesses and reject ten altered observations.
