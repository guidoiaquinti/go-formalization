# Independent review of `encoding/json/v2.len64`

**Verdict: FAITHFUL**

The raw-byte controls count UTF-8 sequence bytes, NUL, and malformed bytes. Native compares string and slice generic calls, including distinct named types.

Pinned Go 1.27.0 and compiled Lean agreed on 3,328 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Eleven literal controls passed and rejected eleven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/value-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/value-meta/review`.

Evidence SHA-256: `fcd98bff1283c6a9d9598d588897f6020f2260b100e4b43c602f4b3e61ea5433`
