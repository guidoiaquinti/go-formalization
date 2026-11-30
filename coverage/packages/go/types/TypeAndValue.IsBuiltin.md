# Independent review of `go/types.TypeAndValue.IsBuiltin`

**Verdict: FAITHFUL**

The predicate tests only builtin mode and leaves the value predicate false.

The pinned Go 1.27.0 replay passed 2,560 native cases per declaration on darwin/arm64. Compiled Lean passed 512 cases covering the byte-width modes and both states of canonical nil identity. The independent control passed 12 literal metadata fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. The claims concern stored metadata and omit type-checker evaluation. [Independent control](../../../../difftest/go/types/type-and-value/review/main.go)

Run the control with `go run ./difftest/go/types/type-and-value/review`.

Evidence SHA-256: `5e66c208b7dd28f4fc15d71461cab2dfe36040fef6b16a3d36be328d42b18dec`

The current Go 1.27.0 darwin/arm64 replay passed 512 exhaustive Lean metadata rows and 2,560 pinned Go rows per method. Twelve fixed controls passed and rejected nine wrong observations. The overlay populates the private operand mode directly and cross-checks stored type and constant values.

Previous fingerprint `ce6eec9507101e539099a597ff81b647c36fca70952d9364c7ffd6b88d06abf0`.
