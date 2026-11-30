# Independent review of `math/big.Int.ModSqrt`

**Verdict: FAITHFUL**

Evidence SHA-256: `b1bc3f8dca1496a1ac42389925d7b9da3cf14eee7e88dee8aaa68e761fa7b491`

Literal controls distinguish matching Jacobi panic text on zero and negative even moduli, a zero residue, a nonresidue with preserved receiver, and the exact output of each of the three positive-prime branches. The native overlay verifies both receiver aliases separately and checks the square identity on success.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 63,766 rows, including 3,766 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Eleven independent literal Go and Lean observations rejected eleven altered results.
