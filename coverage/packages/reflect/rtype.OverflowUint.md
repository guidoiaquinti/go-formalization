# Independent review of `reflect.rtype.OverflowUint`

**Verdict: FAITHFUL**

The proof connects the source-shaped logical shifts to the unsigned range and independently fixes its upper bound for each of the four descriptor classes. A separate theorem fixes the diagnostic for each unsupported descriptor name. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L893-L902) · [Lean model](../../../lean/GoLean/Reflect/TypeOverflowUint.lean)

The differential check passed all 60,121 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Twelve reviewer cases check zero, the fitting maximum, the next value when representable, and rejection of a signed descriptor. Reducing each modeled width by one bit breaks the independent descriptor-range proof. Every fitting maximum contradicts its reduced range. [Comparison](../../../difftest/reflect/type-overflow-uint/check.go) · [Reviewer control](../../../difftest/reflect/type-overflow-uint/review/main.go)

The review covers genuine non-nil descriptors and resolved widths. Metadata construction and invalid descriptors are outside scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.OverflowUint
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-overflow-uint/review
```

Evidence SHA-256: `1930e8e79d8419f7cb1f87e7583b932d2923bad067fc245ec751166fa6d478c2`
