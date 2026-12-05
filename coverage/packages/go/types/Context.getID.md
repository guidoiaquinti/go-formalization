# Independent review of `go/types.Context.getID`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source uses exact comparable Type keys. A hit returns its ID and leaves state unchanged. A miss assigns the current context-local ID, increments the counter and preserves other keys. The equations cover arbitrary initialized, non-overflowing projected states. Native fixtures include two contexts, repeated and distinct genuine descriptors, nil interfaces and typed nil. Locking, overflow and uninitialized maps remain outside scope. [Model](../../../../lean/GoLean/Go/Types/ContextGetID.lean) · [Comparison](../../../../difftest/go/types/context-get-id/check.go)

All 11,112 pinned Go and interpreted Lean cases and three independent model controls passed. Incrementing on a hit, clearing other keys on insertion, and incrementing by two on a miss each failed the registered proof set. With proofs omitted for negative control, those mutations failed reviewer rows 3, 3 and 2, respectively. [Reviewer control](../../../../difftest/go/types/context-get-id/review/main.go)

Evidence SHA-256: `9e94723b12d7157a98d44469957820000b183311bb19495f8bf460af165a614e`
