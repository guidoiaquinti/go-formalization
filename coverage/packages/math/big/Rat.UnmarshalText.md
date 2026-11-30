# Independent review of `math/big.Rat.UnmarshalText`

**Verdict: FAITHFUL**

Evidence SHA-256: `6efb309531878b8b3c70ff4d5dd131c6c5c0ac76ca5973533859902f62cc49c5`

The adapter forwards successful exact parsing to the supplied receiver. On malformed input it quotes the raw octets using the Go string format, including separately escaping malformed UTF-8 and NUL. The literal comparison rejects substituting the replacement rune for the invalid byte.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,122 rows, including 1,122 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Fourteen fixed Go and Lean inputs rejected six altered observations. The token fixture supplies a scripted token or error, while the text fixture compares exact byte diagnostics.
