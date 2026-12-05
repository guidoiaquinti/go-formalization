# Independent review of `errors.as`

**Verdict: FAITHFUL**

The general step equation covers direct assignment before delegation, failed writes preserved during continuation, immediate delegate and unwrap panics, and depth-first traversal over present children ahead of siblings. [Model](../../../lean/GoLean/Errors/As.lean)

Pinned Go 1.27.0 on darwin/arm64 agreed with Lean on 51,021 profiles for this entry point, including 21 fixed profiles and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The shared reviewer control passed. The claim covers projected reflection and delegate outcomes on finite acyclic trees with sufficient traversal fuel. The generic native fixture exercises one concrete pointer error type. [Comparison](../../../difftest/errors/as/check.go) · [Reviewer control](../../../difftest/errors/as/review/main.go)

Evidence SHA-256: `85cae9b403e265629c64d4d2a48101b76bd41387af92f4892af0bf8e744e87f8`

## Previous HOLLOW review

The search checks assignment before callbacks and searches children depth first. The model keeps mutations written by unsuccessful or panicking callbacks. In the native control, a callback in a nested child writes the destination and returns false. The next sibling receives the same cell and succeeds without writing again, and the final panicking sibling is skipped. Dropping the direct assignment write failed errorAsSearch_directFirst.

On Go 1.27.0 darwin/arm64 the shared comparison passed 204,084 profiles, 51,021 per declaration. Sampled trees use PCG seeds (17,0), (103,0), and (2027,0). The independent overlay passed via `go run ./difftest/errors/as/review`. The claim covers projected reflection and delegates in finite acyclic trees with sufficient traversal fuel.

Independent replay on Go 1.27.0 darwin/arm64 passed both registered programs via `go run ./difftest/errors/as/check.go` and `go run ./difftest/errors/as/review/main.go`. 51,021 profiles for the private entry point. The control confirmed a nested delegate’s unsuccessful write survived until a later sibling succeeded with the same destination cell. Sampled cases used PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. [Model](../../../lean/GoLean/Errors/As.lean) · [Comparison](../../../difftest/errors/as/check.go) · [Reviewer control](../../../difftest/errors/as/review/main.go)

The registered theorems establish direct assignment precedence and retention of a delegate write at a leaf. They do not characterize recursion or prove that a retained write crosses an arbitrary child boundary. Reversing sibling order in recursive cases could preserve all three theorems and still fail the native control.

Previous fingerprint: `bbcab439f517b0de8dd7405a82c4c82dd297cea7c563c3c2730ea46e209ccb56`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=errors`. The verdict applies to the recorded scope.
