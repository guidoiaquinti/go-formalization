# Independent review of `encoding/json/v2.sliceLen`

**Verdict: FAITHFUL**

Literal fixtures require the length for a nonempty slice, zero for an empty slice, and zero for a positive-length array.

Pinned Go 1.27.0 and compiled Lean agreed on 3,328 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Eleven literal controls passed and rejected eleven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/value-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/value-meta/review`.

Evidence SHA-256: `86c51c9b258da0c37b8db17cf21e276d43e78e0b91cb9c080a54b4a712cd3da6`
