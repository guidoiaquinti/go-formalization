# Independent review of `encoding/json/v2.isSyntacticError`

**Verdict: FAITHFUL**

A native syntactic error and typed-nil pointer classify as syntactic, while a wrapping error does not. The legacy fatal behavior is observed separately.

Pinned Go 1.27.0 and compiled Lean agreed on 180 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/error-classes/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/error-classes/review`.

Evidence SHA-256: `b4225c4bb0ef37fba5ff6f8177bf3a3696f39c5ce6dbc71ebc95d560c2d722d4`
