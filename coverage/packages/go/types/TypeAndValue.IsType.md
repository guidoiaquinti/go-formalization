# Independent review of `go/types.TypeAndValue.IsType`

**Verdict: FAITHFUL**

The predicate tests only typexpr mode.

The pinned Go 1.27.0 replay passed 2,560 native cases per declaration on darwin/arm64. Compiled Lean passed 512 cases covering the byte-width modes and both states of canonical nil identity. The independent control passed 12 literal metadata fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. The claims concern stored metadata and omit type-checker evaluation. [Independent control](../../../../difftest/go/types/type-and-value/review/main.go)

Run the control with `go run ./difftest/go/types/type-and-value/review`.

Evidence SHA-256: `021c9238bc79ce5a772ec92d7e32c0a18c3b5cbdcd75e554468616ff4c19bf03`

The current Go 1.27.0 darwin/arm64 replay passed 512 exhaustive Lean metadata rows and 2,560 pinned Go rows per method. Twelve fixed controls passed and rejected nine wrong observations. The overlay populates the private operand mode directly and cross-checks stored type and constant values.

Previous fingerprint `0bcf45e861a2b65ce0ad02456a94757e5ac4ba464371db15aa3d43420b8f1c6f`.
