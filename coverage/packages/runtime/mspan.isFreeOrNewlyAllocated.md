# Independent review of `runtime.mspan.isFreeOrNewlyAllocated`

**Verdict: FAITHFUL**

Evidence SHA-256: `8b52db053a6049dfe7c785bc1273d531cbb577b55fa71f9b6b4b3b0c20183967`

Swapping the allocation and scanning thresholds reverses which predicate reaches a clear bit. The direct nil bitmap observation confirms rejection before dereferencing.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 64,608 rows, including 4,608 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal native and Lean rows compared nine fields each and rejected 54 altered fields.
