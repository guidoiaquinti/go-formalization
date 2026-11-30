# Independent review of `encoding/json/v2.uintSet.insert`

**Verdict: FAITHFUL**

The controls exercise low and high insertions, repeated insertion reporting, and sparse high-word growth at index 703. Exact word receipts preserve existing nonzero words and intervening zeros.

Pinned Go 1.27.0 and compiled Lean agreed on 3,456 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Six literal controls passed and rejected six altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/uint-set/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/uint-set/review`.

Evidence SHA-256: `65968a6d5dc4f66501949881891c31f800a09c928f9e0a3a56ebeaf7dfa37d16`
