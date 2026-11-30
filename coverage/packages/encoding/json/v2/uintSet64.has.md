# Independent review of `encoding/json/v2.uintSet64.has`

**Verdict: FAITHFUL**

Literal controls distinguish bit 63 from the first out-of-word index and check the largest index. A high set bit belongs to the actual unsigned word position.

Pinned Go 1.27.0 and compiled Lean agreed on 3,456 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Six literal controls passed and rejected six altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/uint-set/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/uint-set/review`.

Evidence SHA-256: `ebe16ba38fbc4951417f8915e99dda12e09dcbf15dd230073a6d9ff1bd3f24d0`
