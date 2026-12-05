# Independent review of `go/types.subster.func_`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 wrapper preserves a nil function and reuses the original function pointer if the delegated type descriptor is unchanged. For a changed descriptor, `cloneFunc` copies the descriptor, replaces the type and records the original declaration, keeping the remaining metadata. The equations cover each branch for represented descriptors, including arbitrary projected metadata and faults from delegated substitution. General recursive substitution and storage allocation remain outside scope. [Model](../../../../lean/GoLean/Go/Types/SubsterFunc.lean) · [Comparison](../../../../difftest/go/types/subster-func/check.go)

All 19 pinned Go and interpreted Lean rows passed. Five independent model controls passed for nil, unchanged identity, changed original and instantiated functions, and delegated panic. Always copying, replacing an instantiated function's origin, clearing copied metadata, and swallowing the delegated fault each failed the corresponding proof. With proofs omitted for negative control, those mutations failed reviewer rows 2, 4, 3 and 5 respectively. [Reviewer control](../../../../difftest/go/types/subster-func/review/main.go)

Evidence SHA-256: `e6b52e4452a32ce61065fdcbaf13ae89fd427f2558047523436703d2a1d77a26`
