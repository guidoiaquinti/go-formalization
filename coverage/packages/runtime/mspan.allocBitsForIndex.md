# Independent review of `runtime.mspan.allocBitsForIndex`

**Verdict: FAITHFUL**

Evidence SHA-256: `9af8e5b40ca0ffa79979bf21e2152aaf8ca64c390184a7d768398b5a08db258a`

Literal observations check the exact offset, mask and original index, including index 127 across the last byte boundary.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 64,608 rows, including 4,608 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal native and Lean rows compared nine fields each and rejected 54 altered fields.
