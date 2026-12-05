# Independent review of `reflect.rtype.ChanDir`

**Verdict: FAITHFUL**

The pinned method checks the type kind, then reads the outer channel
descriptor's direction. The three direction theorems cover every
modeled channel descriptor. The non-channel theorem gives the exact
panic text for any descriptor display name. The model accepts the
display name as input, which matches the pinned method's use of
`Type.String` in the diagnostic.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L748-L754) · [Lean model](../../../lean/GoLean/Reflect/TypeChanDir.lean)

The scoped Go 1.27.0 darwin/arm64 comparison passed 51 deterministic
profiles. It checks nine static channel types, thirty synthesized
channels and twelve non-channel panic cases. Raw ABI layout and nil
Type are outside scope. [Comparison](../../../difftest/reflect/type-chan-dir/check.go)

The independent reviewer control uses eight literal expectations for
ordinary, named and nested channels and non-channel descriptors.
The pinned method had zero mismatches. Reversing the direction flags
failed four fixtures, inspecting the nested element direction failed
two, using the type kind in the panic message failed two, and
returning a bidirectional flag for non-channels failed three.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.ChanDir
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-chan-dir/control
```

[Runnable reviewer control](../../../difftest/reflect/type-chan-dir/control/main.go)

Evidence SHA-256: `27c370aabb031c44dba0bf12b0f16c59658202ce91f8b0d880d76fb6c5e46675`
