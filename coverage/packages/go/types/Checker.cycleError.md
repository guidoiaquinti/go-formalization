# Independent review of `go/types.Checker.cycleError`

**Verdict: FAITHFUL**

The pinned checker uses the supplied starting index to select the declaration, invalidates the starting alias's RHS before emitting diagnostics, and chooses the headline by cycle length and declaration kind. For multiple declarations it emits all edges in the rotated order and closes the cycle at the selected start. The model's two registered theorems characterize the singleton and general rotated-cycle emissions, including exact diagnostic text and positions and which alias is affected. It accepts resolved names and abstracts the post-call alias effect. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/decl.go#L254) · [Lean model](../../../lean/GoLean/Go/Types/CheckerCycleError.lean)

The exact 428-profile replay passed under Go 1.27.0 and Lean 4.35.0. Four independent controls passed in Go and Lean. The multi-declaration cases use nonmonotone positions and start at a non-alias or a later alias, and check the wraparound edge and unchanged earlier alias. The singleton cases distinguish type and variable headlines. The native control also verifies error metadata and observes the expected alias state when the diagnostics are delivered. The claim covers valid starts, distinct positions, resolved display names, and default enabled reporting. [Comparison](../../../difftest/go/types/checker-cycle-error/check.go) · [Reviewer control](../../../difftest/go/types/checker-cycle-error/review/main.go)

Using index zero for every alias reset, reversing the closing edge, and choosing the singleton headline from start index zero each failed kernel checking in isolation. [Lean model](../../../lean/GoLean/Go/Types/CheckerCycleError.lean)

Evidence SHA-256: `8cce04b3919dd39cee3af59adaede30f4a1d0413544b974448f4adcc551c71eb`
