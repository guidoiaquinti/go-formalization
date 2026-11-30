# Independent review of `math/big.Int.ModInverse`

**Verdict: FAITHFUL**

Evidence SHA-256: `86836772594793a6097622471ef499a2dec88eceb5232e0a70a44a6e7cb1910a`

Signed literal cases distinguish normalization of a negative modulus and a large negative base, and include the canonical zero inverse modulo one. At modulus zero, positive one returns one, positive two has no inverse, and a negative base reaches division by zero. Native comparisons also check aliasing either input and require the receiver to remain unchanged on failure. A nil receiver returns nil for a noncoprime pair, panics for a valid inverse, and still reports division by zero first for a negative base with zero modulus.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 63,803 rows, including 3,803 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Fourteen independent literal Go and Lean observations rejected fourteen altered results.
