# Independent review of `reflect.cvtUintString`

**Verdict: FAITHFUL**

The pinned conversion checks the uint64 image of the signed rune cast before encoding, then builds a value of the requested string type. The registered equality specifies UTF-8 bytes for the original unsigned scalar or U+FFFD for every nonscalar, preserves the destination and normalized read-only state, and clears addressability. It uses the Unicode validity and UTF-8 dependencies for scalar classification and encoding. [Pinned conversion](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3644-L3649) · [Lean model](../../../lean/GoLean/Reflect/CvtUintString.lean)

Pinned Go 1.27.0 and Lean 4.35.0 passed 52,248 exact comparisons on Darwin/arm64, including 1,248 boundary profiles and 17,000 per PCG seed (17,0), (103,0), and (2027,0). Ten independent controls passed the exact conversion using the existing narrow test bridge, with literal byte expectations, a named destination and normal, sticky, and embedded read-only sources. The controls include supplementary scalars, surrogate and out-of-range values, a high word aliasing ASCII after narrowing, and the negative-rune sign-extension case. Dropping read-only state or substituting a fixed destination fails kernel checking. A scratch model without the round-trip guard returns byte 65 for `2^32 + 65`, where the controls require replacement bytes. Invalid reflection kinds, memory layout, and local 32-bit Go execution remain outside the checked scope. [Comparison](../../../difftest/reflect/cvt-uint-string/check.go) · [Reviewer control](../../../difftest/reflect/cvt-uint-string/review/main.go)

Evidence SHA-256: `5ec85e11260dafbd4ae61738c8e23b4036d68393a9dd8537c959ed317cdc8fe9`
