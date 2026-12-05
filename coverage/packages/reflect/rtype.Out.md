# Independent review of `reflect.rtype.Out`

**Verdict: FAITHFUL**

The pinned method checks the receiver kind before indexing the ABI output slice. For functions, it returns the original descriptor at a valid index. Negative and past-end indexes use different bounds diagnostics. The four Lean equations characterize exact identity and all three error branches. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L844-L850) · [Lean model](../../../lean/GoLean/Reflect/TypeOut.lean)

The differential check passed all 1,950 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The seven independent controls use two named result types with the same underlying type, test negative and past-end bounds diagnostics including an empty results list, and test the nonfunction kind guard with both negative and positive invalid indexes. Go controls distinguish a `runtime.Error` bounds panic from the nonfunction string panic. The proofs and control rejected a mutant that reversed the result descriptors and one that gave a negative index priority over a nonfunction receiver. The restored model passed all control cases. [Go comparison](../../../difftest/reflect/type-out/check.go) · [Reviewer control](../../../difftest/reflect/type-out/review/main.go)

Nil types and raw runtime descriptor layout are outside this review.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Out
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-out/review
```

Evidence SHA-256: `f6042df7b5586df14f8b5f4c85b756ab32f139d10fddc71cf63a55824034dc96`
