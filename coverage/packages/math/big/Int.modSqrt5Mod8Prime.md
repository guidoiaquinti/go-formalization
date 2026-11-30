# Independent review of `math/big.Int.modSqrt5Mod8Prime`

**Verdict: FAITHFUL**

Evidence SHA-256: `e39adb58631052d95486e87931d54ad62110aaccae4f67d84a5c574a363e4c23`

The source performs Atkin exponentiation and modular reduction through the alpha and beta products. Literal controls cover modulus five and exponent zero, signed inputs selecting a specific root, nonresidue and composite formula results, and multiword arithmetic. All literals run with a distinct receiver and exact alias with either argument.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 62,509 rows, including 2,509 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Twelve independent literal Go and Lean observations rejected twelve altered results.
