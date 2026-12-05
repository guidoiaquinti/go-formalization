# Independent review of `reflect.makeFloat`

**Verdict: FAITHFUL**

The pinned helper rounds a float64 input to binary32 for a four-byte destination and stores the original binary64 word for an eight-byte destination. The narrow equation independently specifies exponent regions, quotient rounding to nearest even, and signed result assembly, with a separate theorem for NaN classification. The wide theorem pins the complete word, including NaN sign and payload. The equations fix the target identity and both normalized flag words. Kernel checking rejected dropping the wide sign, discarding permissions, and rounding every tie upward. The tie mutant maps `0x3ff0000010000000` to `0x3f800001`, where the independent native control requires `0x3f800000`. [Pinned helper](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3528-L3538) · [Lean model](../../../lean/GoLean/Reflect/MakeFloat.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 51,512 exact profiles and twelve independent paired controls on Darwin/arm64. The main corpus checks 512 boundary profiles and 17,000 inputs per PCG seed (17,0), (103,0), and (2027,0). The controls check even and odd midpoint rounding, a point just above a midpoint, negative half-subnormal signed zero, the overflow threshold, a narrow NaN, and exact wide signaling-NaN, zero, finite, and subnormal words. They also check named destination identities and literal flags. Narrow and widened public NaN payloads, arbitrary flags, exception flags, and physical allocation remain outside the checked scope. [Comparison](../../../difftest/reflect/make-float/check.go) · [Reviewer control](../../../difftest/reflect/make-float/review/main.go)

Evidence SHA-256: `4572b3e4af545a7f543fe6ea397ede56e1a389d97b259e50aa818aa97984c422`
