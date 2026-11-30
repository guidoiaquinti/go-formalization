# Independent review of `encoding/json/v2.SemanticError.Unwrap`

**Verdict: FAITHFUL**

Controls distinguish exact nil, EOF and ordinary cause identities and observe the nil receiver failure as a native nil pointer dereference.

Pinned Go 1.27.0 and compiled Lean agreed on 1,200 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Seven literal controls passed and rejected seven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/error-structures/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/error-structures/review`.

Evidence SHA-256: `83f1a0e6ee063a817859cad43b712a9efc0287a66398a43904c9a199b6c6da43`
