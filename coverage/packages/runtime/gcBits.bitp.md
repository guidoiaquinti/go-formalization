# Independent review of `runtime.gcBits.bitp`

**Verdict: FAITHFUL**

Evidence SHA-256: `86fec1616254686031da4e0b9ebefdabd3320af499a4983de1336034232d50f8`

Bit seven selects mask 128 at byte zero and bit eight selects mask one at byte one. The last tested bit selects mask 128 at byte fifteen.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 64,608 rows, including 4,608 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal native and Lean rows compared nine fields each and rejected 54 altered fields.
