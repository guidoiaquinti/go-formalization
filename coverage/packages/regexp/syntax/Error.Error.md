# Independent review of `regexp/syntax.Error.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `d73e5e249a58cc116780814647f6f7afa906e7eab0251dab341e38c04cba8b2a`

Exact literal messages keep expression backticks, raw NUL, and malformed bytes between the fixed separators.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 60,800 seeded and boundary rows. Eight independent literal rows passed and rejected eight altered results.
