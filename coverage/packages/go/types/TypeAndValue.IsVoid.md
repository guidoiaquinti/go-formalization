# Independent review of `go/types.TypeAndValue.IsVoid`

**Verdict: FAITHFUL**

The predicate tests only novalue mode.

The pinned Go 1.27.0 replay passed 2,560 native cases per declaration on darwin/arm64. Compiled Lean passed 512 cases covering the byte-width modes and both states of canonical nil identity. The independent control passed 12 literal metadata fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. The claims concern stored metadata and omit type-checker evaluation. [Independent control](../../../../difftest/go/types/type-and-value/review/main.go)

Run the control with `go run ./difftest/go/types/type-and-value/review`.

Evidence SHA-256: `be93f0f026b56cf89924c35d8340a942beaa237b62f1e05a77f76de0b91b1e74`

The current Go 1.27.0 darwin/arm64 replay passed 512 exhaustive Lean metadata rows and 2,560 pinned Go rows per method. Twelve fixed controls passed and rejected nine wrong observations. The overlay populates the private operand mode directly and cross-checks stored type and constant values.

Previous fingerprint `bff994b6533006fa21bdc40a824bcf021ca581eee0d1432d154bdc31ef99787a`.
