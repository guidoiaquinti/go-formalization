# Independent review of `math/big.Int.modSqrtTonelliShanks`

**Verdict: FAITHFUL**

Evidence SHA-256: `f15efc2458e5d9492673dd46a72705b7de810c28e1139219dbbffcf576a77237`

Exact root literals exercise an initial value already equal to one and several descending order sequences, including seven updates at p=257. At p=97, five is the first Jacobi nonresidue, and starting at the next nonresidue would select the opposite root for the signed literal. The native overlay checks receiver identity, input preservation and the modular square for each alias case.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 63,766 rows, including 3,766 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Eleven independent literal Go and Lean observations rejected eleven altered results.
