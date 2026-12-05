# Independent review of `reflect.rtype.OverflowFloat`

**Verdict: FAITHFUL**

The Float32 theorem independently characterizes the overflow result using binary64 exponent and fraction fields. Its strict fraction bound excludes both signs of MaxFloat32 itself, and the finite exponent condition excludes NaNs and infinities. Separate equations fix the Float64 result and the exact diagnostic for unsupported kinds. [Pinned dispatch](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L871-L880) · [Pinned Float32 check](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L1998-L2003) · [Lean model](../../../lean/GoLean/Reflect/TypeOverflowFloat.lean)

The differential check passed all 60,131 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Twenty-five reviewer cases check both signs of MaxFloat32, its binary64 neighbors, MaxFloat64, infinity, and NaN against both descriptor widths, plus an unsupported descriptor. Counting MaxFloat32 itself as overflow contradicted two controls. Counting nonfinite inputs as overflow contradicted four. Both mutations broke the Float32 theorem. [Comparison](../../../difftest/reflect/type-overflow-float/check.go) · [Reviewer control](../../../difftest/reflect/type-overflow-float/review/main.go)

Numeric conversion and NaN payload preservation are outside scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.OverflowFloat
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-overflow-float/review
```

Evidence SHA-256: `50d0e0f5e3fec568658f31394301ce62cb3d09746c3558e4b8e487807ad46e5c`
