# Independent review of `reflect.rtype.Len`

**Verdict: FAITHFUL**

The pinned checker tests the type kind and returns the stored array length as a Go int. The model takes the already valid native length and proves the result is independent of the element size. Its non-array case carries through the original type display name in the exact panic text. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L804-L810) · [Lean model](../../../lean/GoLean/Reflect/TypeLen.lean)

The differential check passed all 606 deterministic profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The independent control checked six cases, including zero and nested arrays, a named array, a maximum-length array descriptor with zero-sized elements, and array-pointer and slice panics. A mutant that returned the product of length and element size instead of length was rejected by the array equation and the control. It returned 28 instead of 7 for the named array. The restored model passed all control cases. [Go comparison](../../../difftest/reflect/type-len/check.go) · [Reviewer control](../../../difftest/reflect/type-len/review/main.go)

The tested array descriptors have lengths that fit in native Go int. Nil types and runtime memory layout are outside scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Len
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-len/review
```

Evidence SHA-256: `559aebfc78a32a1c1a63fb78bff4aaa5237a7fa4f769e1b9048d4c7a10907f97`
