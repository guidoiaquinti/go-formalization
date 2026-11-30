# Independent review of `go/types.TypeAndValue.Addressable`

**Verdict: FAITHFUL**

The predicate requires variable mode. Map indexes remain assignable and fail this predicate.

The pinned Go 1.27.0 replay passed 2,560 native cases per declaration on darwin/arm64. Compiled Lean passed 512 cases covering the byte-width modes and both states of canonical nil identity. The independent control passed 12 literal metadata fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. The claims concern stored metadata and omit type-checker evaluation. [Independent control](../../../../difftest/go/types/type-and-value/review/main.go)

Run the control with `go run ./difftest/go/types/type-and-value/review`.

Evidence SHA-256: `4c4eb681f4953c07b1f0bbfa2087c83297e631042a802ad2075e318db9a1ea14`

The current Go 1.27.0 darwin/arm64 replay passed 512 exhaustive Lean metadata rows and 2,560 pinned Go rows per method. Twelve fixed controls passed and rejected nine wrong observations. The overlay populates the private operand mode directly and cross-checks stored type and constant values.

Previous fingerprint `7e0a20bc64e2f385554cfe2aba3a2adf261cfada6cee5ddec25e32ae561c186b`.
