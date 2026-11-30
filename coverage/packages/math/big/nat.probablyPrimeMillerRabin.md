# Independent review of `math/big.nat.probablyPrimeMillerRabin`

**Verdict: FAITHFUL**

Evidence SHA-256: `f738c8cfd8d34685a4825beba52463316faf46ce2b32ed7afba6de3b16f3e83f`

Fixed controls distinguish both small-magnitude panics from a zero round budget and a forced last base. The native legacy stream seeded by 91 first gives masked value 121, which must be rejected, then accepts value 80. Base 82 passes that composite, whereas forced base two fails it. For 2047 the forced and random outcomes reverse. The model bounds rejection sampling and the full driver fails if it exhausts that budget.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 127,196 rows, including 7,196 boundaries and 120,000 sampled rows at seeds 17, 2718 and 65537. Nineteen independent literal Go and Lean observations rejected nineteen altered results.
