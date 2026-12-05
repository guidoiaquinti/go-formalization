# Independent review of `reflect.rtype.MethodByName`

**Verdict: FAITHFUL**

The pinned method delegates for interface descriptors. For concrete descriptors it returns a miss when uncommon metadata is absent, otherwise uses a bytewise lower bound in the exported method table and requires exact equality. The Lean partition theorem ties the chosen index to both the lookup result and exact equality under the sorted-table partition invariant. Removing that equality check failed the theorem. Method-table construction and signature resolution remain outside the model. [Pinned method](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L678-L708) · [Interface delegate](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L1050-L1062) · [Lean model](../../../lean/GoLean/Reflect/TypeMethodByName.lean)

All 200 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64. All 16 independent Go controls passed. They use method expressions for concrete signature and entry-PC expectations, literal interface metadata including the hidden method, and exact misses for partial names, case variants, a decomposed spelling, embedded NUL, and invalid bytes. Accepting any lower-bound entry failed eight cases. Case-folded comparison failed two, excluding unexported interface methods failed one, and consulting method index zero on all matches failed three. [Comparison](../../../difftest/reflect/type-method-by-name/check.go) · [Runnable control](../../../difftest/reflect/type-method-by-name/control/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.MethodByName
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-method-by-name/control
```

Evidence SHA-256: `9368a07063a36dcbbfe1ec5573096d22621a9d8d2c12383be55b0d4957941d7f`
