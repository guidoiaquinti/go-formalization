# Independent review of `regexp/syntax.dumpInst`

**Verdict: FAITHFUL**

Evidence SHA-256: `7dd0f262a7e7ff7f37b0efecde74cc429b9214d56596f868800c95151f12ba46`

The original builder prefix remains byte-identical, even for invalid bytes and a terminating NUL. Instruction output is appended, including the nonnil versus nil distinction.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 60,800 seeded and boundary rows. Eight independent literal rows passed and rejected eight altered results.
