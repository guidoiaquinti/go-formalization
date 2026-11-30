# Independent review of `regexp/syntax.Inst.MatchRunePos`

**Verdict: FAITHFUL**

Evidence SHA-256: `8dd4bba1e7b9eaa713284de0978cf3d47aab458038b372cfe72531ba5ffa9bde`

The exact Unicode simple-fold orbit admits Kelvin sign and sigma variants only with FoldCase enabled. A negative rune still matches itself without folding to the replacement rune. Unsorted short pairs expose early linear exit, while overlapping longer pairs expose the exact binary midpoint and an odd trailing rune is ignored.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 65,336 seeded and boundary rows. Eighteen independent literal rows passed and rejected eighteen altered results.
