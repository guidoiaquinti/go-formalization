# Independent review of `reflect.rtype.NumIn`

**Verdict: FAITHFUL**

The pinned method rejects nonfunction kinds with the receiver's display name and otherwise returns the stored input slot count. The Lean equations establish that the result is independent of the output count and variadic marker. A variadic parameter contributes one input slot. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L828-L834) · [Lean model](../../../lean/GoLean/Reflect/TypeNumIn.lean)

The differential check passed all 255 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The seven independent controls cross fixed and variadic function types with zero or two results, and check a method expression, a no-input function with results, and the exact panic for a pointer to a function. The proofs and control rejected three mutants: including output slots in the input count, dropping the variadic slot, and omitting the type name from the panic. The restored model passed all control cases. [Go comparison](../../../difftest/reflect/type-num-in/check.go) · [Reviewer control](../../../difftest/reflect/type-num-in/review/main.go)

Nil types and raw runtime descriptor layout are outside this review.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.NumIn
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-num-in/review
```

Evidence SHA-256: `78d455b8b1bd0b3a5e5db533f9c95f502cd5c1758c3e85cf086759d1a92a33da`
