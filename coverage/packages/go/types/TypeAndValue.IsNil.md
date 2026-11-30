# Independent review of `go/types.TypeAndValue.IsNil`

**Verdict: FAITHFUL**

The predicate requires both value mode and identity with the canonical untyped-nil Basic pointer. A separate Basic with identical data and a nil Type interface both fail.

The pinned Go 1.27.0 replay passed 2,560 native cases per declaration on darwin/arm64. Compiled Lean passed 512 cases covering the byte-width modes and both states of canonical nil identity. The independent control passed 12 literal metadata fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. The claims concern stored metadata and omit type-checker evaluation. [Independent control](../../../../difftest/go/types/type-and-value/review/main.go)

Run the control with `go run ./difftest/go/types/type-and-value/review`.

Evidence SHA-256: `94423f3f56901ee9de4e12d75e2140c27ca210ef526f53db18f7b484d9564115`

The current Go 1.27.0 darwin/arm64 replay passed 512 exhaustive Lean metadata rows and 2,560 pinned Go rows per method. Twelve fixed controls passed and rejected nine wrong observations. The overlay populates the private operand mode directly and cross-checks stored type and constant values.

Previous fingerprint `32b461675479fd30461e568a36c0411a7200232d9f5ff456b549afa1caa1c23a`.
