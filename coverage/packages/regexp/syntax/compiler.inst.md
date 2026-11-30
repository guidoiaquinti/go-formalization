# Independent review of `regexp/syntax.compiler.inst`

**Verdict: FAITHFUL**

Evidence SHA-256: `0716083fbe1d557ea244aca94a184efaafcc71d07e699409fa14b327e4dc85dd`

A fresh instruction preserves the chosen opcode including 255, with the remaining fields zero. The fragment observes the original program length as its nullable index.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 76,384 seeded and boundary rows. Six independent native rows and twelve literal Lean rows across signed widths passed, rejecting their altered outcomes.
