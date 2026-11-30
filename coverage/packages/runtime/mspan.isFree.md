# Independent review of `runtime.mspan.isFree`

**Verdict: FAITHFUL**

Evidence SHA-256: `7dbbf82010dabf690cfc9fb4ae62c8222ebf787f252754a05960b866d662639f`

Equal threshold reaches the bitmap, a higher allocation threshold rejects, and a set bit is allocated. The separate nil bitmap bridge observation confirms short-circuiting.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 64,608 rows, including 4,608 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal native and Lean rows compared nine fields each and rejected 54 altered fields.
