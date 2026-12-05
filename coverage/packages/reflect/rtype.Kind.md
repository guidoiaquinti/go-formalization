# Independent review of `reflect.rtype.Kind`

**Verdict: FAITHFUL**

The pinned method forwards `Kind_` from the runtime type descriptor. The Lean projection equation returns that byte for all inputs and the second equation proves independence from `TFlag`. The native bridge reads both fields from genuine descriptors. [Pinned reflect source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L626) · [Pinned ABI accessor](https://github.com/golang/go/blob/go1.27.0/src/internal/abi/type.go#L197) · [Lean model](../../../lean/GoLean/Reflect/TypeKind.lean)

The differential check passed all 86 deterministic profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The independent Go control checked named and unnamed struct descriptors with different flags and the same kind, plus pointer, slice and array descriptors. The companion Lean cases varied flags while holding the struct kind constant. A mutant that added the flags to the stored kind failed the projection proof and returned 280 instead of 25 on the second control row. The restored model passed all five control cases. [Go comparison](../../../difftest/reflect/type-kind/check.go) · [Reviewer control](../../../difftest/reflect/type-kind/review/main.go)

Nil types, synthetic invalid descriptors and the runtime memory layout are outside this review. The bridge reads genuine descriptors without creating pointer values or altering their fields.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Kind
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-kind/review
```

Evidence SHA-256: `1d5a0b211f08be2a43cc49c4f7b8b834a7cfc20f34f392e88670fe2b994d3c86`
