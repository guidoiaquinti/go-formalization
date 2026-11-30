# Independent review of `math/big.Int.modSqrt3Mod4Prime`

**Verdict: FAITHFUL**

Evidence SHA-256: `e30bfc7016e5da639c1ae7affad6d84058686f1c26a4529be9429fe6ab981557`

The pinned shortcut computes a positive exponent from the modulus and delegates to signed modular exponentiation. Literal controls check negative residues, zero residue, a 127-bit prime, and composite moduli whose formula returns a value without providing a square root. All literals run with a distinct receiver and exact alias with either argument.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 62,509 rows, including 2,509 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Twelve independent literal Go and Lean observations rejected twelve altered results.
