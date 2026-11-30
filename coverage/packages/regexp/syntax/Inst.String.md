# Independent review of `regexp/syntax.Inst.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `0bba9f564bf27c4eae19e9a9209f842f7647a22a931e7df4a5c8f8cd60391e35`

Nil and nonnil empty runes have different output for InstRune. Other literals distinguish folded rune flags, unknown opcodes, ASCII escaping, invalid-rune replacement, and supplementary scalar escape widths.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 60,800 seeded and boundary rows. Eight independent literal rows passed and rejected eight altered results.
