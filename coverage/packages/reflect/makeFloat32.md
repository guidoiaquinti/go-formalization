# Independent review of `reflect.makeFloat32`

**Verdict: FAITHFUL**

The pinned helper assigns the supplied float32 into storage for the exact requested type and returns an indirect, nonaddressable reflection value with the normalized read-only flags. The result equality preserves every binary32 word and fixes the destination and full flag value. Kernel checking rejected setting the quiet bit on NaN words, clearing the sign bit, and discarding the read-only permission. The quieting mutant turns signaling `0x7f800001` into `0x7fc00001`, while the native storage control reads the original word. [Pinned helper](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3541-L3546) · [Lean model](../../../lean/GoLean/Reflect/MakeFloat32.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 51,384 exact profiles and nine independent paired controls on Darwin/arm64. The main corpus checks 384 boundary profiles and 17,000 inputs per PCG seed (17,0), (103,0), and (2027,0). The controls check zeros, the smallest subnormal, a finite neighbor, infinity, signed signaling NaNs and distinct quiet payloads, with literal exact flags and named and builtin destinations. Public widened NaNs are checked by classification. Arbitrary flags, other destination kinds, exception flags, and physical allocation remain outside the checked scope. [Comparison](../../../difftest/reflect/make-float32/check.go) · [Reviewer control](../../../difftest/reflect/make-float32/review/main.go)

Evidence SHA-256: `af4d0abecb7984bf71b2554848f5c41a67f9f380a63d2c970e1e250b9adc44e9`
