# Independent review of `encoding/json/v2.isFatalError`

**Verdict: FAITHFUL**

The legacy controls distinguish direct syntactic and native I/O errors from wrapped equivalents. The default flag case remains fatal even for a nil error interface.

Pinned Go 1.27.0 and compiled Lean agreed on 180 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/error-classes/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/error-classes/review`.

Evidence SHA-256: `f31ba7a49121abf9df9d71726040849d2b49cb067a39acdb517f1f9790730eac`
