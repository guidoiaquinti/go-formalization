# Independent review of `encoding/json/v2.isSemanticError`

**Verdict: FAITHFUL**

The controls distinguish the direct SemanticError and its typed-nil pointer from a wrapping error. The direct predicate observes dynamic type without dereferencing its payload.

Pinned Go 1.27.0 and compiled Lean agreed on 180 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/error-classes/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/error-classes/review`.

Evidence SHA-256: `fdef77a352491e1e0c703e53d9d67defd955387e80f5554b416d545a82d61ccd`
