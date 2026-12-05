# Independent review of `reflect.structType.Field`

**Verdict: FAITHFUL**

The three equations establish the bounds diagnostic and all projected fields of the result. For valid indices, the theorem checks the selected type identity, name, tag, embedded flag, offset, visibility-dependent package path, and singleton index. The Go comparison uses the exact private method, with static offsets checked against compiler layout. Its dynamic fixtures exercise both index storage paths by sampling on both sides of 256. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L1167-L1202) · [Lean model](../../../lean/GoLean/Reflect/StructField.lean)

The differential check passed all 32 cases on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Six reviewer cases exercised a dynamic hidden field with an explicit package path and raw tag, an embedded pointer, a Unicode export, and both bounds failures. Dropping the tag disagreed on one case, dropping the owner on two, and forcing index zero on three. Applying each mutation to the shared Lean field projection broke the valid-field theorem used by the private model. [Comparison](../../../difftest/reflect/struct-field/check.go) · [Reviewer control](../../../difftest/reflect/struct-field/review/main.go)

Index backing storage, allocator behavior, malformed descriptors, and layout construction are outside scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=structType.Field
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/struct-field/review
```

Evidence SHA-256: `d44c0e0dccb7aa2f84f9b49e2dcdcb0b16b0c5535b386ee780852654c7f8a657`
