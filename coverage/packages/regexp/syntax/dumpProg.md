# Independent review of `regexp/syntax.dumpProg`

**Verdict: FAITHFUL**

Evidence SHA-256: `cfa4cec1b6b044b255b40137e35397eae4678d3d8a54723c30913a40860ac04e`

Tests compare an existing nonempty builder before the complete listing, with a separate empty-program row that leaves prior contents untouched.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 60,800 seeded and boundary rows. Eight independent literal rows passed and rejected eight altered results.
