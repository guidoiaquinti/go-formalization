# Independent review of `errors.AsType`

**Verdict: FAITHFUL**

The public starts the private search with an unallocated scratch slot. The failure theorem quantifies over the fuel and full search and shows that a failed search returns zero even if a delegate previously wrote to its scratch slot. [Model](../../../lean/GoLean/Errors/As.lean)

Pinned Go 1.27.0 on darwin/arm64 agreed with Lean on 51,021 profiles for this entry point, including 21 fixed profiles and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The shared reviewer control passed. The claim covers projected reflection and delegate outcomes on finite acyclic trees with sufficient traversal fuel. The generic native fixture exercises one concrete pointer error type. [Comparison](../../../difftest/errors/as/check.go) · [Reviewer control](../../../difftest/errors/as/review/main.go)

Evidence SHA-256: `6e6c4a7098d99a9bcf3606982bb35e1f0af777edcf6814cd044232a2b7d88fdb`

## Previous HOLLOW review

The source returns zero and false for nil and begins a nonnil search with a nil scratch cell. The model shows that a direct match leaves this cell unallocated. Native public tests observe scratch only if it is passed to a callback. The control checks that a successful callback can reuse a previous write and that a failed search returns zero despite a write. Starting with an allocated scratch cell failed errorAsType_directLeavesCellUnallocated.

On Go 1.27.0 darwin/arm64 the shared comparison passed 204,084 profiles, 51,021 per declaration. Sampled trees use PCG seeds (17,0), (103,0), and (2027,0). The independent overlay passed via `go run ./difftest/errors/as/review`. The claim covers projected reflection and delegates in finite acyclic trees with sufficient traversal fuel.

Independent replay on Go 1.27.0 darwin/arm64 passed both registered programs via `go run ./difftest/errors/as/check.go` and `go run ./difftest/errors/as/review/main.go`. 51,021 profiles for the public generic entry point. The control checked that an unsuccessful search returns the zero result even if the delegate wrote to the cell. Sampled cases used PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. [Model](../../../lean/GoLean/Errors/As.lean) · [Comparison](../../../difftest/errors/as/check.go) · [Reviewer control](../../../difftest/errors/as/review/main.go)

The theorems establish zero and false for nil input and a direct match from the initial scratch state. There is no registered result for recursive or delegated successful matches, or for returning zero after an unsuccessful delegate writes. Ignoring the outcome of every custom delegate would preserve both theorem conclusions.

Previous fingerprint: `4dd5a759c0f8e3f56b5ab228407cd1514e2c4a3952e95a3b30862b19898a4ae6`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=errors`. The verdict applies to the recorded scope.
