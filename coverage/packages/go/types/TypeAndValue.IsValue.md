# Independent review of `go/types.TypeAndValue.IsValue`

**Verdict: FAITHFUL**

The predicate accepts constant, variable, map index, value, comma-ok and comma-error modes. In particular, the comma-error mode is a value and has no ok result.

The pinned Go 1.27.0 replay passed 2,560 native cases per declaration on darwin/arm64. Compiled Lean passed 512 cases covering the byte-width modes and both states of canonical nil identity. The independent control passed 12 literal metadata fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. The claims concern stored metadata and omit type-checker evaluation. [Independent control](../../../../difftest/go/types/type-and-value/review/main.go)

Run the control with `go run ./difftest/go/types/type-and-value/review`.

Evidence SHA-256: `45d806bb5e97bbd76b47e51cacb937315fb1fdc35fd4a826bf722fc7bccc2391`

The current Go 1.27.0 darwin/arm64 replay passed 512 exhaustive Lean metadata rows and 2,560 pinned Go rows per method. Twelve fixed controls passed and rejected nine wrong observations. The overlay populates the private operand mode directly and cross-checks stored type and constant values.

Previous fingerprint `e20c6a330ef06d6c14fcc7625b41d242f6540c813e52fe44fd82cf208fa50ad3`.
