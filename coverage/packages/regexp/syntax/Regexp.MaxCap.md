# Independent review of `regexp/syntax.Regexp.MaxCap`

**Verdict: FAITHFUL**

Evidence SHA-256: `724cafb9dac8d3bc3a9bb84a17f8dd109035371668ada7c6f0074edd2ef6d1f9`

Native fixtures check repeated shared capture nodes, capture traversal through children, nil child failure, and a negative capture index on a leaf. The maximum includes capture fields only on capture operations.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 64,214 seeded and boundary rows. Eleven independent literal rows passed and rejected eleven altered results.
