# Independent review of `regexp/syntax.Prog.skipNop`

**Verdict: FAITHFUL**

Evidence SHA-256: `319556bebe3841165caf1f77a489d10ec6095654e60afdf464bb3e060e2b4a3a`

The native fixture compares the returned address with an element of the original instruction slice. Captures and no-ops are skipped until the original non-skipped instruction, and an invalid entry index produces a bounds panic. The bridge applies the uint32 conversion to the signed start value; negative one fails and 2^32 wraps to zero on the tested host. Reachable nonterminating cycles are outside scope.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 65,336 seeded and boundary rows. Eighteen independent literal rows passed and rejected eighteen altered results.
