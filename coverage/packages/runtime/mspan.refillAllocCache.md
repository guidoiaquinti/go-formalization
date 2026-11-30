# Independent review of `runtime.mspan.refillAllocCache`

**Verdict: FAITHFUL**

Evidence SHA-256: `9d60ac98d4ce3b699a0a79f989c2bc4023a18916fee131c81d3a3500e8e19c49`

Distinct bytes at unaligned windows encode little-endian positions, and all eight positions contribute before complement. An all-zero word refills to all ones.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 64,608 rows, including 4,608 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal native and Lean rows compared nine fields each and rejected 54 altered fields.
