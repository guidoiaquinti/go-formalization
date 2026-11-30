# Independent review of `encoding/json/v2.uintSet.has`

**Verdict: FAITHFUL**

The controls distinguish the low word, the first high word, an unallocated word and an already set high bit. Both membership queries run before and after insertion.

Pinned Go 1.27.0 and compiled Lean agreed on 3,456 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Six literal controls passed and rejected six altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/uint-set/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/uint-set/review`.

Evidence SHA-256: `14d36a00153d4ae4fb5b8e421052fdd6cb90b178c43d8ef0908acd9ee92a7f7e`
