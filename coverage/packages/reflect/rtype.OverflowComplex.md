# Independent review of `reflect.rtype.OverflowComplex`

**Verdict: FAITHFUL**

The narrow theorem characterizes overflow as a disjunction over the two independently specified binary64 component ranges. The component specification excludes infinities and NaNs and uses the strict MaxFloat32 threshold. The wide result and unsupported diagnostic have separate equations. [Pinned dispatch](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L860-L869) · [Pinned component check](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L1998-L2003) · [Lean model](../../../lean/GoLean/Reflect/TypeOverflowComplex.lean)

The differential check passed all 61,051 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Eleven reviewer cases include asymmetric overflow with an infinity or NaN in the other component, a pair with both components overflowing, fitting limits, and an unsupported descriptor. Requiring both components to overflow disagreed on two controls. Ignoring either component disagreed on one control each. All three mutations broke the narrow theorem. [Comparison](../../../difftest/reflect/type-overflow-complex/check.go) · [Reviewer control](../../../difftest/reflect/type-overflow-complex/review/main.go)

Numeric conversion, NaN payload preservation, and invalid descriptors are outside scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.OverflowComplex
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-overflow-complex/review
```

Evidence SHA-256: `2193a82ac8fb1012ce8378a0c79f1e73d7daf25a33fd781a2455e8f3081309c1`
