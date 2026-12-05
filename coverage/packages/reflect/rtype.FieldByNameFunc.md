# Independent review of `reflect.rtype.FieldByNameFunc`

**Verdict: FAITHFUL**

The pinned wrapper rejects a nonstruct descriptor before delegating. A struct with no fields returns a miss for a nil callback, while the first field of a nonempty struct triggers a runtime panic when the callback is nil. For a present pure predicate, the wrapper delegates to the separately reviewed private lookup. The Lean theorems characterize all four wrapper outcomes. Changing nil callbacks to miss on every struct failed the nonempty proof. [Pinned wrapper](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L796-L802) · [Lean model](../../../lean/GoLean/Reflect/TypeFieldByNameFunc.lean) · [Private lookup review](structType.FieldByNameFunc.md)

All 63 exact Go–Lean profiles and eight independent Go controls passed on Go 1.27.0 darwin/arm64. The controls check the exact kind diagnostic without callback invocation, nil callbacks on empty and nonempty structs, and metadata for a promoted field selected by a prefix predicate. Premature nil rejection failed two cases, silently accepting the wrong kind failed three, invoking a callback before validating kind failed two, and treating all nil callbacks as misses failed two. Callback trace on valid structs, arbitrary callback panics, and index backing identity remain outside scope. [Comparison](../../../difftest/reflect/type-field-by-name-func/check.go) · [Runnable control](../../../difftest/reflect/type-field-by-name-func/control/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.FieldByNameFunc
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-field-by-name-func/control
```

Evidence SHA-256: `3d87b813b653baa511e40662d005ca72adb27855e9c4fe9610e9ff229d360678`
