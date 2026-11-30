# Independent review of `go/types.TypeAndValue.Assignable`

**Verdict: FAITHFUL**

The predicate accepts variable and map-index modes.

The pinned Go 1.27.0 replay passed 2,560 native cases per declaration on darwin/arm64. Compiled Lean passed 512 cases covering the byte-width modes and both states of canonical nil identity. The independent control passed 12 literal metadata fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. The claims concern stored metadata and omit type-checker evaluation. [Independent control](../../../../difftest/go/types/type-and-value/review/main.go)

Run the control with `go run ./difftest/go/types/type-and-value/review`.

Evidence SHA-256: `066cad18ef5fe3af8f8b641e5408e757c3420d3998ed27cc76e969f5daea2bae`

The current Go 1.27.0 darwin/arm64 replay passed 512 exhaustive Lean metadata rows and 2,560 pinned Go rows per method. Twelve fixed controls passed and rejected nine wrong observations. The overlay populates the private operand mode directly and cross-checks stored type and constant values.

Previous fingerprint `716653c605c9e82b2d074e94ffe15a647693d92cbe67ac3fdaca52a24d2dab0c`.
