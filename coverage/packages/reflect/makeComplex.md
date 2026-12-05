# Independent review of `reflect.makeComplex`

**Verdict: FAITHFUL**

The pinned helper converts each component to binary32 for an eight-byte destination and stores both original binary64 words for a sixteen-byte destination. The narrow equation identifies the original real and imaginary inputs of each independently specified scalar narrowing call. The wide equation pins both words, including NaN sign and payload. The equations fix the target identity and both normalized flag words. Kernel checking rejected copying the real input to the narrow imaginary result, swapping the wide words, and discarding permissions. [Pinned helper](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3550-L3560) · [Lean model](../../../lean/GoLean/Reflect/MakeComplex.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 67,384 exact profiles and twelve independent paired controls on Darwin/arm64. The main corpus checks 16,384 boundary profiles and 17,000 inputs per PCG seed (17,0), (103,0), and (2027,0). The controls assign different behaviors to the two components, including even and odd ties, below and at overflow, signed half-subnormal and a neighboring minimum subnormal, and NaN in either component. Wide results preserve two distinct signaling-NaN words and signed zeros exactly. The controls also check named destinations and literal flags. Narrow and widened public NaN payloads, arbitrary flags, exception flags, and physical allocation remain outside the checked scope. [Comparison](../../../difftest/reflect/make-complex/check.go) · [Reviewer control](../../../difftest/reflect/make-complex/review/main.go)

Evidence SHA-256: `8f6349f8803a8a869629ab9d06cfdf3a4c99a0d4d2225de377f367558b56a72f`
