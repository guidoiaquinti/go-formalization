# Independent review of `go/types.Context.update`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source asserts before touching the cache on a nil candidate. It returns the first instance in the selected bucket with structurally identical instance type and leaves state intact. On a miss it appends the candidate and original origin and arguments, leaving other buckets unchanged. The matching key here is the cached instance type. The proof covers arbitrary projected buckets, and the native fixture also checks the stored argument slice identity. Hash construction, concurrency, debug panic and writes through a zero-value context remain outside scope. [Model](../../../../lean/GoLean/Go/Types/ContextUpdate.lean) · [Comparison](../../../../difftest/go/types/context-update/check.go)

All 1,872 pinned Go and interpreted Lean cases and three independent model controls passed. Clearing state on nil rejection, choosing the last match, prepending a missed candidate, clearing other buckets, and reordering stored arguments each failed the registered proof set. With proofs omitted for negative control, those mutations failed reviewer rows 1, 2, 3, 3 and 3, respectively. [Reviewer control](../../../../difftest/go/types/context-update/review/main.go)

Evidence SHA-256: `0b91e682f9e4c16b7a75d0b552a0c670fe568e098a5f3d3fca68ba243d923975`
