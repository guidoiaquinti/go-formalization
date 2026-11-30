# Independent review of `math/big.Float.sqrtInverse`

**Verdict: FAITHFUL**

Evidence SHA-256: `c8d6af6c254ded299515760a54a34c8365d5624af6380140fa6f1d9053320bcc`

The depth boundary at precision 21 versus 22 distinguishes use of the binary64 reciprocal seed from the first nearest-even update. For operand 25/64, ToZero gives 5/8 at p21 and 2621439/4194304 at p22, while ToPositiveInf gives 1310721/2097152 and 5/8 respectively. A p22 alias literal verifies the exact value and mode on the same pointer.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 73,686 rows, including 13,686 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Fourteen independent literal Go and Lean observations rejected fourteen altered results.
