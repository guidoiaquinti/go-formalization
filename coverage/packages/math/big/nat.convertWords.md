# Independent review of `math/big.nat.convertWords`

**Verdict: FAITHFUL**

Evidence SHA-256: `691b33951e86cb6f7f1e53b9f3d6cc1ebbe44fdb930a6e86bb22a715191459a9`

Changing the leaf size enables or disables recursive division without changing sufficiently sized output. Fixed decimal and hexadecimal cases distinguish right padding from left zero padding and distinguish a short iterative buffer retaining the low digits from retaining the high digits.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,792 rows, including 792 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven fixed Go and Lean observations rejected seven altered results; a separate native test checked decimal cache growth and distinct nondecimal storage.
