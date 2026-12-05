# Independent review of `go/types.Context.lookup`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 lookup examines the selected hash bucket, returns the first instance whose origin and ordered type arguments are identical, and returns nil when no entry matches. The proofs cover local bucket dependence and arbitrary matching and nonmatching entry sequences. Native fixtures use genuine type descriptors, including distinct structurally identical arguments and hash collisions. Identity internals, hash construction, debug-only panic and concurrency are outside scope. [Model](../../../../lean/GoLean/Go/Types/ContextLookup.lean) · [Comparison](../../../../difftest/go/types/context-lookup/check.go)

All 4,215 pinned Go and interpreted Lean cases and four independent model controls passed. Reading the wrong bucket, choosing the last match, ignoring the origin, and ignoring the arguments each failed the registered proof set. With proofs omitted for negative control, those mutations failed reviewer rows 1, 2, 2 and 2, respectively. [Reviewer control](../../../../difftest/go/types/context-lookup/review/main.go)

Evidence SHA-256: `99ab28e6b0325f808c610d26405fb8e06af6155085b789bb67005815c50fb490`
