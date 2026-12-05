# Independent review of `go/types.subster.typ`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source preserves basic descriptors, looks up parameters once, and rebuilds the modeled aggregate descriptors only when a child changes. Array and slice cases call `typOrNil`, while the modeled required children call `typ` and propagate nil-type panics. The equations compose over arbitrary finite trees of the represented constructors. Nil-valued Go map entries project to an absent binding, as the native encoder omits them. Other descriptor kinds, typed nil descriptors, and allocator mechanics remain outside scope. [Model](../../../../lean/GoLean/Go/Types/SubsterTyp.lean) · [Comparison](../../../../difftest/go/types/subster-typ/check.go)

All 912 pinned Go and interpreted Lean cases and six independent model controls passed. Panicking on a nil slice element, accepting a nil pointer base, following a parameter binding transitively, requiring both map children to change, and marking identical parameter replacement as changed each failed the registered proof set. With proofs omitted for negative control, those mutations failed reviewer rows 2 through 6, respectively. [Reviewer control](../../../../difftest/go/types/subster-typ/review/main.go)

Evidence SHA-256: `9b3eae2becd3b1c7204208a385723fe3fac14e13395e99b35727cc505827a13a`
