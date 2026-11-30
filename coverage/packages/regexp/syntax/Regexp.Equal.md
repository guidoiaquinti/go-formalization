# Independent review of `regexp/syntax.Regexp.Equal`

**Verdict: FAITHFUL**

Evidence SHA-256: `7da4e5188d8345438a0961c3fdb17aff7fd49008904e8f48df5ed3e1414cba58`

Literal rows distinguish an ignored literal flag from FoldCase, the WasDollar end-text flag, child ordering, and the missing child bounds panic. A mismatched NonGreedy flag returns before invalid child indexing. Two nil references compare equal.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 64,214 seeded and boundary rows. Eleven independent literal rows passed and rejected eleven altered results.
