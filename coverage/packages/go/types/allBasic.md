# Independent review of `go/types.allBasic`

**Verdict: FAITHFUL**

Evidence SHA-256: `765f2748000d5a116353859851c1448113ee6b57184f6b8656d0ea5e0145ad1b`

Tests the BasicInfo mask on the underlying type for nonparameters, or independently on every specific term of a type parameter. A parameter with no specific terms returns false. The declaration-specific fixed fixtures reject mutations that accepts an unrestricted parameter by vacuity, accepts one matching term in a union, or omits type parameter alias resolution.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 99,328 exhaustive finite type-view, term-set and BasicInfo fixtures. Ten fixed reviewer fixtures rejected ten altered observations. The Lean inputs project alias resolution, Underlying and term-set normalization.
