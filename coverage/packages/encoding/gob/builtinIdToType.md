# Independent review of `encoding/gob.builtinIdToType`

**Verdict: FAITHFUL**

The pinned helper returns the exact optional entry at an in-range signed ID in the fixed builtin snapshot. Its two equations cover every signed ID and every projected table, fixing descriptor identity and the nil result outside the snapshot. Kernel checking rejected dropping the negative guard, returning the index as the identity, and using a fallback slot for high IDs. [Pinned helper](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/type.go#L179-L195) · [Lean model](../../../../lean/GoLean/Encoding/Gob/BuiltinIdToType.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 116,540 exact comparisons and 12 independent paired controls on Darwin/arm64. The main corpus exhausts signed int16, adds four signed int32 endpoints, and samples 17,000 inputs per PCG seed (17,0), (103,0), and (2027,0). The controls check builtin boolean, string, wire and map descriptor pointer identity and use projection tokens distinct from their indices. A newly registered ordinary local struct receives a live ID while its builtin lookup still returns nil, confirming that the helper uses the builtin snapshot. Registry initialization, concurrent mutation, and wire behavior remain outside scope. [Comparison](../../../../difftest/encoding/gob/builtin-id-to-type/check.go) · [Reviewer control](../../../../difftest/encoding/gob/builtin-id-to-type/review/main.go)

Evidence SHA-256: `ed4e5975181740e65b272be243192b0228477046d87c964b4a08879d534b323d`
