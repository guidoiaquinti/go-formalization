# Independent review of `regexp/syntax.Regexp.CapNames`

**Verdict: FAITHFUL**

Evidence SHA-256: `cf4a4277f1abf90d113442cca4dff7e1e5c6d226673456bbc30145b912b0f17e`

Raw names containing malformed bytes and repeated names produce the expected slot sequence. A duplicate capture visited twice overwrites earlier writes, a missing child panics, and negative maxima distinguish negative allocation length and later bounds.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 64,214 seeded and boundary rows. Eleven independent literal rows passed and rejected eleven altered results.
