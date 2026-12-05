# Independent review of `errors.Join`

**Verdict: FAITHFUL**

The pinned source counts nonnil interfaces before making a slice with that exact capacity. It returns nil for a zero count, otherwise appends each surviving interface once, in source order. The Lean proof derives the exact capacity and list from filtering the original slots. The Go comparison observes wrapper unwrapping, identity order, capacity and independent storage. Allocation and the error formatting method are outside this model.

The independent Go control combines a typed nil whose Error method panics, a nested join, and a distinct final error with two nil slots. It checks all three retained identities, capacity and preservation after mutating the caller's slice. It also checks the all-nil result. A mutant reversing retained slots failed the modeled order theorem. Run `go run ./difftest/errors/join/review/main.go` and `make diff TARGET=errors PACKAGE=errors SYMBOL=Join`.

The independent exact run agreed on 51,008 profiles on Go 1.27.0 darwin/arm64, with PCG seeds (17,0), (103,0), and (2027,0).

Independent replay on Go 1.27.0 darwin/arm64 passed both registered programs via `go run ./difftest/errors/join/check.go` and `go run ./difftest/errors/join/review/main.go`. 51,008 exact profiles. The controls distinguished filtering typed nil, flattening a nested join, and sharing the caller’s input slice. Sampled cases used PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. [Model](../../../lean/GoLean/Errors/Join.lean) · [Comparison](../../../difftest/errors/join/check.go) · [Reviewer control](../../../difftest/errors/join/review/main.go)

Evidence SHA-256: `f9d9aa9abc5faec8b3550c50b5b490a3f772b34ed0266bb15764b8e11ea6c1ba`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=errors`. The verdict applies to the recorded scope.
