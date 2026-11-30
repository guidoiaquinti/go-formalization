# Independent review of `regexp/syntax.compiler.fail`

**Verdict: FAITHFUL**

Evidence SHA-256: `a5b9e5d4909fe0c60a28c5fd7b58d6996652ca6fd6fb21fa297a0a22e0d73fed`

The resulting fragment is zero and nonnullable even when the receiver has no program.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 76,384 seeded and boundary rows. Six independent native rows and twelve literal Lean rows across signed widths passed, rejecting their altered outcomes.
