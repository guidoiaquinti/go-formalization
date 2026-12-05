# Independent review of `reflect.cvtFloat`

**Verdict: FAITHFUL**

The pinned float32-to-float32 path copies the stored word directly, preserving signaling NaNs. The corresponding theorem fixes all bits and destination metadata. The independent widening equation fixes sign, exponent, fraction and subnormal normalization for float32-to-float64. Both float64 routes use the exact binary64 accessor word and the previously reviewed constructor equations for storage or nearest-even narrowing. Kernel checking rejected disabling the float32 bypass, dropping read-only permissions, and dropping the normal mantissa during widening. [Pinned conversion](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3619-L3627) · [Lean model](../../../lean/GoLean/Reflect/CvtFloat.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 51,768 exact comparisons and 12 independent paired controls on Darwin/arm64. The main corpus checks 768 boundary profiles and 17,000 inputs per PCG seed (17,0), (103,0), and (2027,0). The controls cover all four width routes using literal words for same-width signaling NaN payloads, signed zero, finite widening, a negative subnormal, and two nearest-even midpoint cases. They also check named source and destination types and literal normalized flags. Converted NaN payloads, invalid values and targets, exception flags, and physical allocation remain outside scope. [Comparison](../../../difftest/reflect/cvt-float/check.go) · [Reviewer control](../../../difftest/reflect/cvt-float/review/main.go)

Evidence SHA-256: `f560b2c4715929441f16c1b1b3318e74ec0ae4db86e1d21cc55ed303f6860afe`
