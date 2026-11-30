# Independent review of `math/big.Int.Rand`

**Verdict: FAITHFUL**

Evidence SHA-256: `123c1b87eea3bbebc328a8d9c85d745127ff67a2f01ca41217f8ef7d8b39f491`

Negative and zero limits produce canonical nonnegative zero with nil magnitude and consume no source draws, including when the receiver aliases the limit. Positive cases check receiver identity, alias behavior and exact source consumption with the same independent literal scripts.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,220 rows, including 220 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Five independently selected literal scripts rejected eight altered observations. The evidence concerns deterministic scripted draws and canonical finite operands.
