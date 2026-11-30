# Independent review of `encoding/json/internal/jsonwire.TruncatePointer`

**Verdict: FAITHFUL**

Evidence SHA-256: `2c3ec248190719067d0f290b9d64e9f22add69cdbbc1d7a5196bc583c4c9dc20`

The truncation adjusts the budget to slash boundaries, trims incomplete UTF-8 fragments at both cuts and emits the ellipsis and separators from the omitted region. Independent literals check exact slash output, both multibyte cuts, and a zero budget.

Pinned Go 1.27.0 darwin/arm64 and Lean passed 4,232 fixed rows and 60,000 samples at seeds 17, 2718 and 65537. Ten independent literal controls rejected ten altered outcomes across the suite.
