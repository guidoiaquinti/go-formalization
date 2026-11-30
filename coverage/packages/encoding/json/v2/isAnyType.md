# Independent review of `encoding/json/v2.isAnyType`

**Verdict: FAITHFUL**

The literal controls include any and a named empty interface as well as distinct one- and two-method interfaces.

Pinned Go 1.27.0 and compiled Lean agreed on 3,328 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Eleven literal controls passed and rejected eleven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/value-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/value-meta/review`.

Evidence SHA-256: `8bcdd9825606e0b107afb117438cf1013d064bc0d4919f8a7240b016c8804e81`
