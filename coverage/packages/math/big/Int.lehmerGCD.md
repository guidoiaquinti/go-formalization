# Independent review of `math/big.Int.lehmerGCD`

**Verdict: FAITHFUL**

Evidence SHA-256: `0bdca4b4c1d5fa582ee1385893fb36e0e465dcd474903a8fcc9c03f59673ec34`

Pinned sign normalization and input swap map the Euclidean coefficient pair back to the original order. Equal-magnitude and exact-divisibility controls distinguish the selected coefficients from other valid Bezout pairs. A signed asymmetric multiword case and a long consecutive Fibonacci pair check the exact coefficients after batched updates and terminal Euclidean steps.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 59,648 rows, including 461 boundaries and 59,187 sampled rows at seeds 17, 2718 and 65537. Nine independent literal Go and Lean observations rejected nine altered results.
