# Independent review of `regexp/syntax.compiler.cap`

**Verdict: FAITHFUL**

Evidence SHA-256: `a86828f8c05198bea24ab0117ca3c6d16365b7061d7a0c3154c715ffbf16b2b3`

Capture appends its argument and names its Out slot, and extends the bound only if the native signed argument plus one exceeds the old NumCap. The exact 64-bit and 32-bit computations differ at 2^31 minus one, 2^32 minus one, and an initially negative bound. Only the native host profile was executed in Go.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 76,384 seeded and boundary rows. Six independent native rows and twelve literal Lean rows across signed widths passed, rejecting their altered outcomes.
