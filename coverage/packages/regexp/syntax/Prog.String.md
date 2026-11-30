# Independent review of `regexp/syntax.Prog.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `33fbda7f5e2949265f0ff83d995458017e2ead670b263c1f4295cd1869467b0c`

Independent lines use minimum width three, a tab and a newline. An exact start match adds the sole asterisk; negative or out-of-range Start does not. The 1,001-line literal covers the first four-digit index.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 60,800 seeded and boundary rows. Eight independent literal rows passed and rejected eight altered results.
