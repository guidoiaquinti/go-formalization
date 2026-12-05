# Independent review of `go/types.subster.var_`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 wrapper returns nil for a nil variable, preserves the original pointer when the type descriptor is unchanged, and otherwise delegates to `cloneVar`. The latter copies the variable, replaces its type and records its declaration origin. The proofs cover both origin states for a changed descriptor, arbitrary projected metadata, and the propagated error from delegated substitution. The native fixture checks whole variable values and source stability using genuine descriptors. Recursive type substitution and exact storage allocation remain outside scope. [Model](../../../../lean/GoLean/Go/Types/SubsterVar.lean) · [Comparison](../../../../difftest/go/types/subster-var/check.go)

All 20 pinned Go and interpreted Lean comparison rows passed. Five independent model controls passed for nil, unchanged identity, changed original and instantiated variables, and delegated panic. Always copying, replacing an instantiated variable's origin, clearing copied metadata, and swallowing the delegated fault each failed the corresponding proof. With proofs omitted for negative control, those mutations failed reviewer rows 2, 4, 3 and 5 respectively. [Reviewer control](../../../../difftest/go/types/subster-var/review/main.go)

Evidence SHA-256: `ad7cdbfafe96a6462d057e5c6ce197e789d27368d25d76c7738b139cb80ce363`
