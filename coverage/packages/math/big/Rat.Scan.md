# Independent review of `math/big.Rat.Scan`

**Verdict: FAITHFUL**

Evidence SHA-256: `52e3957dc901072eb59464aba924c759fedb0fcba0abaf3b9b6937ddb1c95238`

The token callback occurs exactly once with whitespace skipping and the rational token predicate. Its error wins over verb validation and receiver access. The fixed controls distinguish the complete seven-verb set, an unsupported Unicode lookalike and syntax failure after a supported verb.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,122 rows, including 1,122 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Fourteen fixed Go and Lean inputs rejected six altered observations. The token fixture supplies a scripted token or error, while the text fixture compares exact byte diagnostics.
