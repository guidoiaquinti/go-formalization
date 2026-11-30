# Independent review of `runtime.addrRanges.removeGreaterEqual`

**Verdict: FAITHFUL**

Evidence SHA-256: `42220ec9f7239052372c1e0c5b121e8f62397f17834bd07d2773e6b4b0abe7a7`

A cut at a base removes that entire range and all successors. An interior cut clips the containing range, while a gap or exact limit preserves the predecessor. Literal receipts compare every endpoint and the resulting total.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,576 rows, including 576 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent native rows and twenty literal Lean rows (both arena offsets) rejected 120 altered field combinations. The amd64 offset has no native replay on this host.
