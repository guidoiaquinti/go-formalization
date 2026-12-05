# Independent review of `reflect.rtype.Comparable`

**Verdict: FAITHFUL**

The repaired scalar theorem classifies every kind independently of the model list. A separate theorem covers empty structs, and the original equations cover array and field recursion. I reapplied the Int deletion in a scratch copy. The compiled proof now rejects the mutation.

The worker comparison passed 102 deterministic type profiles and six native interface-value controls. Five independent Go controls cover Int, an interface type, an empty struct, a zero-length slice array, and a struct with a map field. Excluding Int fails one control. [Runnable control](../../../difftest/reflect/type-comparable/review/main.go)

Run `go run ./difftest/reflect/type-comparable/review` with Go 1.27.0.

### Earlier HOLLOW review

The pinned method tests whether the type descriptor has an equality function. The model captures type eligibility through scalar kinds, array elements, and struct fields. Its registered equations constrain interface types, array recursion, and nonempty struct recursion. They leave the classification of other scalar kinds unconstrained.

Deleting kind 2, the Go Int kind, from the comparable list left all four theorem statements kernel-checked and also proved that the mutant reports false for Int. The pinned Go helper returns true for Int, as exercised by the existing differential. A specification of all scalar kinds and empty structs needs to constrain the recursive model. [Model](../../../lean/GoLean/Reflect/TypeComparable.lean) · [Comparison](../../../difftest/reflect/type-comparable/check.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Comparable
```


Evidence SHA-256: `c3d12e1ff9818208c1fcfa063551727317d387f31e2da33b6be520db74e761b3`
