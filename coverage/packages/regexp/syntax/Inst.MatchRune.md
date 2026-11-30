# Independent review of `regexp/syntax.Inst.MatchRune`

**Verdict: FAITHFUL**

Evidence SHA-256: `403e92405f60471a2d5b7b094ca012f718e403d7b7c0a4b81581adf1b3849a89`

The boolean is tied to the returned match index rather than an independent range predicate. Folded singletons, a sparse gap, an unsorted early miss and an odd range tail distinguish return paths.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 65,336 seeded and boundary rows. Eighteen independent literal rows passed and rejected eighteen altered results.
