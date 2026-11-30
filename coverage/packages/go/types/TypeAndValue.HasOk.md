# Independent review of `go/types.TypeAndValue.HasOk`

**Verdict: FAITHFUL**

The predicate accepts map-index and comma-ok modes. Comma-error has a different classification.

The pinned Go 1.27.0 replay passed 2,560 native cases per declaration on darwin/arm64. Compiled Lean passed 512 cases covering the byte-width modes and both states of canonical nil identity. The independent control passed 12 literal metadata fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. The claims concern stored metadata and omit type-checker evaluation. [Independent control](../../../../difftest/go/types/type-and-value/review/main.go)

Run the control with `go run ./difftest/go/types/type-and-value/review`.

Evidence SHA-256: `bd98b774389a635f55dcc60713540c9719a99b08a12d6dc5606e5a060342f69f`

The current Go 1.27.0 darwin/arm64 replay passed 512 exhaustive Lean metadata rows and 2,560 pinned Go rows per method. Twelve fixed controls passed and rejected nine wrong observations. The overlay populates the private operand mode directly and cross-checks stored type and constant values.

Previous fingerprint `44d20df46c3c9c17762825118a0e23033c4aa89f9f5312de3c1d8b67008fc2ff`.
