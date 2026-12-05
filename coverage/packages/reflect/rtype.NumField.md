# Independent review of `reflect.rtype.NumField`

**Verdict: FAITHFUL**

The pinned implementation checks the struct kind and returns the length of the direct field metadata. The Lean equations establish that each embedded entry contributes one regardless of its child count, and that non-struct descriptors produce the type-specific diagnostic. The native comparison uses genuine descriptors and passed all 94 deterministic cases, including synthesized structs through 1,024 fields. Internal representation and nil Type are outside scope. [Model](../../../lean/GoLean/Reflect/TypeNumField.lean) · [Comparison](../../../difftest/reflect/type-num-field/check.go)

Four independent controls cover the empty struct, direct fields, an embedded three-field struct alongside a blank field, and a pointer panic with literal text. Flattening the embedded entry produces four fields instead of two and fails one fixture. [Reviewer control](../../../difftest/reflect/type-num-field/review/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.NumField
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-num-field/review
```

Evidence SHA-256: `d1a7d27b7dadea773f3f82e0a3d7870fedf28e8806a3f9dba381d30bb569ed99`
