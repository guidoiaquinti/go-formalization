# Independent review of `runtime.gcBits.bytep`

**Verdict: FAITHFUL**

Evidence SHA-256: `c7e7f0b0c2140043173b6b85999e448d1e2ade4d75effadfc7f6ccce27c41a90`

The direct overlay subtracts the actual base address from the returned address in the isolated live bitmap. Literal reads check byte windows at offsets zero, one, two and eight.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 64,608 rows, including 4,608 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal native and Lean rows compared nine fields each and rejected 54 altered fields.
