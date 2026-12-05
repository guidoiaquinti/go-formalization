# Independent review of `reflect.structType.FieldByIndex`

**Verdict: FAITHFUL**

The pinned private method initializes the receiver type, then advances across each path component from left to right. Between components it follows one pointer if the pointee is a struct. Field lookup propagates the first invalid step and preserves the terminal field's local offset and singleton index. The wrapper theorem relates the exact modeled entry to a first field lookup followed by a monadic fold over the remaining path. Truncating the modeled wrapper path after its first component failed that theorem. This review covers the private wrapper, its fold theorem, and the exact native entry. The imported public-model dependency has its own independent review. [Pinned private method](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L1216-L1229) · [Lean model](../../../lean/GoLean/Reflect/StructFieldByIndex.lean) · [Public evidence review](rtype.FieldByIndex.md)

All 91 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64. All 11 independent controls passed. They use independent struct layouts, a named pointer to a struct, tagged unexported metadata, and direct expectations for empty paths and the first panic. Stopping after the first path component failed seven, accumulating the root field's offset failed three, substituting the entire input index path failed three, and setting nonzero empty-path metadata failed two. Indexes were read without modifying their backing storage. [Comparison](../../../difftest/reflect/struct-field-by-index/check.go) · [Runnable control](../../../difftest/reflect/struct-field-by-index/control/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=structType.FieldByIndex
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/struct-field-by-index/control
```

Evidence SHA-256: `1f25a47f029b5cc7439e0d43663ef668cac24b176fda7b94c59a39208953d03c`
