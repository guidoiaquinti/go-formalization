# Independent review of `regexp/syntax.bw`

**Verdict: FAITHFUL**

Evidence SHA-256: `91df965ff940c381167561524c0f69c40fcda6eeed45534b5042abd647cf9ef9`

The builder retains its initial bytes and appends arguments in order, including empty arguments and arbitrary bytes.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 60,800 seeded and boundary rows. Eight independent literal rows passed and rejected eight altered results.
