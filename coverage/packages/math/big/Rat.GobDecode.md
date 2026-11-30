# Independent review of `math/big.Rat.GobDecode`

**Verdict: FAITHFUL**

Evidence SHA-256: `30857c1fa6212fa0034f4afc9dc3f6e3d2c12d917f59369f3b90570502fa7b5d`

The sign bit sets the numerator sign even for zero, while the existing denominator sign survives magnitude replacement, including a zero denominator. Nil receivers return the length and version errors before a write. At the modeled 32-bit boundary, 0x7ffffffa reaches the payload-size check and 0x7ffffffb is rejected as an invalid length. The native arm64 run observes buffer-too-small for both.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 67,683 rows, including 7,683 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Eleven fixed Go fixtures passed on darwin/arm64, and their 22 width-specific Lean observations passed. The 32-bit cases are a Lean comparison and source review, with no native 32-bit execution.
