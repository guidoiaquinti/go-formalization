# Independent review of `math/big.nat.random`

**Verdict: FAITHFUL**

Evidence SHA-256: `eacc83ad48985109f4a947904d7e357f8bb9d72b99718be8914dcc537d98e7f9`

A candidate equal to the limit is rejected. Literal scripts distinguish low and high 32-bit draws, the full-width mask at 64 bits, clipping at 65 bits, and consuming exactly the candidates up to the first admission. The native probe starts with exact alias of the destination and bound and checks both disjoint result storage and preservation of the bound.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,220 rows, including 220 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Five independently selected literal scripts rejected eight altered observations. The evidence concerns deterministic scripted draws and canonical finite operands.
