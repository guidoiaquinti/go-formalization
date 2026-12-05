# Independent review of `reflect.rtype.Key`

**Verdict: FAITHFUL**

The pinned method checks the type kind and returns the map's key type
descriptor. Otherwise it panics and includes the actual type's display
name. The map theorem preserves the exact key descriptor identity for
any element identity and display name. The non-map theorem gives the
complete diagnostic for any display name. The comparison checks actual
descriptor identity and panic text independently.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/reflect/map.go#L16-L22) · [Lean model](../../../lean/GoLean/Reflect/TypeKey.lean)

The scoped Go 1.27.0 darwin/arm64 comparison passed 99 deterministic
profiles. It checks six literal map types, eighty key and element
combinations and thirteen non-map panic cases. Nil Type, map values
and runtime descriptor layout remain outside the scope.
[Comparison](../../../difftest/reflect/type-key/check.go)

The independent reviewer control uses seven literal outcomes,
including named keys that share an underlying integer type and a
generic map with an array key. The pinned method had zero mismatches.
Returning the element type failed four fixtures. Erasing named
integer key identity failed three. Accepting a pointer to a map
failed one. Using the type kind in the panic message failed three.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Key
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-key/control
```

[Runnable reviewer control](../../../difftest/reflect/type-key/control/main.go)

Evidence SHA-256: `e80847d0617130cf00eb9b7b29276040bf227b70c93196b7ad81f64fe67e8495`
