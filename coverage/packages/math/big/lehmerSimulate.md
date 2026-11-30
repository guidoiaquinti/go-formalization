# Independent review of `math/big.lehmerSimulate`

**Verdict: FAITHFUL**

Evidence SHA-256: `f11f51bdbdec33274eae88aa06061579ff03b8aa0bfc3268b7edd1bd9dffde00`

The pinned routine aligns the highest word of both operands to the highest set bit in A. Equal, one-word-shorter and two-word-shorter inputs distinguish the three B extraction branches. Independent literals check rejection of equal aligned windows, inclusive boundaries in both Collins comparisons, and exact one-, two-, three- and five-step outcomes with all four unsigned coefficients and parity. The native overlay also verifies operand preservation.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,755 rows, including 755 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independent literal Go and Lean observations rejected nine altered results.
