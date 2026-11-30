# Independent review of `math/big.divisors`

**Verdict: FAITHFUL**

Evidence SHA-256: `555034f342705211060916090323a98568cce8ab5b355dcecff25d80527ce812`

The fixed table records 10^38 and the second optimized power 10^77, whose 256-bit window admits one additional factor over 10^76. The hexadecimal fixture exercises a different extended window. A native cache growth probe compares pointer identity across different requested lengths and verifies separate nondecimal storage.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,792 rows, including 792 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven fixed Go and Lean observations rejected seven altered results; a separate native test checked decimal cache growth and distinct nondecimal storage.
