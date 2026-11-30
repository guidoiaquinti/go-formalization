# Independent review of `regexp/syntax.ErrorCode.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `917b689eacc270b15ee65ccbdac128a698148147d7d6ba0fa4677a7459bfb8be`

An arbitrary error code containing NUL and malformed UTF-8 is returned byte-for-byte, including an empty code.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 60,800 seeded and boundary rows. Eight independent literal rows passed and rejected eight altered results.
