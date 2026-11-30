# Independent review of `math/big.nat.probablyPrimeLucas`

**Verdict: FAITHFUL**

Evidence SHA-256: `576f5a55e9e6310e0917c4b2fbbb327888eb1ad892740816d2a64463aa0555fa`

Independent literals cover the early zero and parity exits, Jacobi-zero acceptance and rejection, the P=40 square exit, the V/U acceptance and rejection conditions, a fixed point at V=2, and a late zero after repeated doubling for the 127-bit Mersenne prime. Composite 989 passes this Lucas test. Both panic classes are modeled guard outcomes without a native triggering input in the reviewed suite.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 70,014 rows, including 10,014 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Sixteen independent literal Go and Lean observations rejected sixteen altered results.
