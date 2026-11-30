# Independent review of `math/big.nat.divRecursiveStep`

**Verdict: FAITHFUL**

Evidence SHA-256: `7854145e98cbc60a76ada9b47a66a42d8e8c3edc843a9fdcb6df4f3387c0687d`

The normalized dividend may have actual backing padding. Zero clears all provided quotient words, while a nonzero shorter dividend leaves both buffers unchanged. A 39-word divisor overwrites active quotient digits, including a zero leading digit when it fits, while a 40-word divisor adds to existing words. Direct controls omit the optional zero leading digit from the quotient slice and expose the different wrap results also in a one-word all-ones destination. The native oracle independently checks all guard words, the unchanged divisor, and the live scratch prefix and restored mark.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 62,016 rows, including 2,016 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent literal Go and Lean observations rejected ten altered results.
