# Independent review of `go/types.Checker.verify`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source builds the substitution map and checks arity before visiting bounds. It normalizes each visited parameter bound before substitution, checks its corresponding argument, and returns the first failing index and cause. Missing context therefore asserts after the first normalization when arity is valid and nonempty. The native fixture checks implicit bound normalization and explicit type-set initialization as evidence of which bounds were visited. The model proves the visit count and outcome for each projected branch. Internal constraint resolution and diagnostic construction remain outside scope. [Model](../../../../lean/GoLean/Go/Types/CheckerVerify.lean) · [Comparison](../../../../difftest/go/types/checker-verify/check.go)

All 41 pinned Go and interpreted Lean cases and six independent model controls passed. Skipping the arity check, asserting missing context before counting the first normalization, shifting the failure index, erasing the cause, and clearing the visit count on success each failed the registered proof set. With proofs omitted for negative control, those mutations failed reviewer rows 1, 2, 3, 3 and 4 respectively. [Reviewer control](../../../../difftest/go/types/checker-verify/review/main.go)

Evidence SHA-256: `8ae9c27599fa9f04e5f95ad3da01245f1a9b7c4556d8b2f3d7d3e2a0b0c76f33`
