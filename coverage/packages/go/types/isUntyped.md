# Independent review of `go/types.isUntyped`

**Verdict: FAITHFUL**

Evidence SHA-256: `52005c7109202a10d66e051890969be2bc9c531809c0e7cc88f79568029467f2`

Returns the complement of isTyped. The declaration-specific fixed fixture rejects a mutation that omits direct untyped Basic.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 50,560 exhaustive finite type-view and BasicInfo fixtures. Twenty fixed reviewer fixtures rejected twenty altered observations. The Lean inputs project alias resolution and Underlying rather than modeling the type checker.
