# Independent review of `encoding/json/v2.indirectType`

**Verdict: FAITHFUL**

The native controls observe underlying identity only for unnamed pointer types and preserve a named pointer. A separate native assertion checks a double pointer unwraps exactly one level.

Pinned Go 1.27.0 and compiled Lean agreed on 3,328 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Eleven literal controls passed and rejected eleven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/value-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/value-meta/review`.

Evidence SHA-256: `d7f9e078a12dc2e257b3235602fc3cc1112fea2408e08eec70442ac195d52f1e`
