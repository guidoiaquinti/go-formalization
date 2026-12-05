# Independent review of `reflect.rtype.FieldAlign`

**Verdict: FAITHFUL**

The pinned method delegates to the ABI accessor that widens the stored field-alignment byte. The Lean projection equation returns that byte for every input, and the second equation proves independence from variable alignment. [Pinned reflect source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L624) · [Pinned ABI accessor](https://github.com/golang/go/blob/go1.27.0/src/internal/abi/type.go#L470) · [Lean model](../../../lean/GoLean/Reflect/TypeFieldAlign.lean)

The differential check passed all 43 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The independent Go control checked four field offsets obtained from the compiler. All native descriptors in the comparison had equal field- and variable-alignment bytes. Independence for differing bytes is established by the Lean proof and four synthetic metadata controls. The control rejected a mutant that selected variable alignment by reporting 8 instead of 4 for the first row. The projection equation also rejected that mutation, and the restored model passed all controls. [Go comparison](../../../difftest/reflect/type-field-align/check.go) · [Reviewer control](../../../difftest/reflect/type-field-align/review/main.go)

The native fixtures use genuine descriptors. Nil types and raw runtime memory layout are outside this review.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.FieldAlign
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-field-align/review
```

Evidence SHA-256: `0bb4ddcd90236cf15919019b45354d285f3e53965188f1c53f3a83ee006adcfb`
