# Independent review of `reflect.cvtComplex`

**Verdict: FAITHFUL**

The initial proof was HOLLOW for ordinary complex64 widening. Its component equality assumed the accessor result, and its sole complex64 literal case used a NaN and signed zero. Removing the finite normal mantissa contribution from the accessor still compiled that proof. For a complex64 source with words `(0x3f800001, 0xc0000000)` and a complex128 destination, the mutant returned `(0x3ff0000000000000, 0xc000000000000000)`. The native independent control requires `(0x3ff0000020000000, 0xc000000000000000)`.

The repaired equations state widening of each binary32 component by its sign, exponent, fraction and subnormal normalization. The complex64-to-complex64 equation then independently selects scalar narrowing for each widened component. The binary64 identity accessor and the reviewed constructor equations cover both complex128 input routes. The repaired bridge proof fails with the mantissa mutation, and the component theorem fails with reversed accessor components. [Pinned conversion](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3630-L3632) · [Lean model](../../../lean/GoLean/Reflect/CvtComplex.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 63,288 exact profiles and twelve independent paired controls on Darwin/arm64. The main corpus checks 12,288 boundary profiles and 17,000 inputs per PCG seed (17,0), (103,0), and (2027,0). The controls cover all four width routes with asymmetric components, finite widening, subnormals, rounding ties, overflow, signed zero, classified converted NaNs and exact wide stored NaN words. They also check named destinations and literal flags. Converted NaN payloads, invalid values and targets, exception flags, and physical allocation remain outside scope. [Comparison](../../../difftest/reflect/cvt-complex/check.go) · [Reviewer control](../../../difftest/reflect/cvt-complex/review/main.go)

Evidence SHA-256: `8dc4e5c8642e600cc6800248eaf57334cf70eebed7febdbd3b210e0c7aa769ae`
