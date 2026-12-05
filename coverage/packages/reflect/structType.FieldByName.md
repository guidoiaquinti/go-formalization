# Independent review of `reflect.structType.FieldByName`

**Verdict: FAITHFUL**

The pinned private method returns the first matching direct field, returns a miss for an empty query, and otherwise delegates embedded lookup. The private model's direct and first-terminating-frontier theorems connect the wrapper to the public model's independently characterized embedded transitions. Filtering out paths deeper than two in the private wrapper failed the terminating-frontier theorem. This review covers the exact private entry. The shared public-model dependency has its own independent review; equivalence of the internal queue algorithms remains outside the claim. [Pinned private method](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L1340-L1364) · [Lean model](../../../lean/GoLean/Reflect/StructFieldByName.lean) · [Public evidence review](rtype.FieldByName.md)

All 184 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64. All nine independent controls passed. They verify literal metadata for a deep promoted field and a hidden field, direct shadowing, first direct blank-field selection, an empty query, and ambiguity in a shared embedding with a deeper candidate. Dropping deep matches or dropping their path prefixes each failed two witnesses. Selecting an ambiguous field failed one. Returned indexes were read without modifying their backing storage. [Comparison](../../../difftest/reflect/struct-field-by-name/check.go) · [Runnable control](../../../difftest/reflect/struct-field-by-name/control/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=structType.FieldByName
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/struct-field-by-name/control
```

Evidence SHA-256: `ba8f0143421f4ae5576bc572404fb5efd8ba33e0e257c6960bea2884b252815b`
