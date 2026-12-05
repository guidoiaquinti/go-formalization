# Independent review of `errors.asType`

**Verdict: FAITHFUL**

The general step equation covers direct assertions without disturbing scratch, allocation at the first custom call, writes and reuse across descendants and siblings, and early termination with the precise trace. Native controls check cell identity. Resetting the scratch slot before multiple-child traversal broke the general proof. [Model](../../../lean/GoLean/Errors/As.lean)

Pinned Go 1.27.0 on darwin/arm64 agreed with Lean on 51,021 profiles for this entry point, including 21 fixed profiles and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The shared reviewer control passed. The claim covers projected reflection and delegate outcomes on finite acyclic trees with sufficient traversal fuel. The generic native fixture exercises one concrete pointer error type. [Comparison](../../../difftest/errors/as/check.go) · [Reviewer control](../../../difftest/errors/as/review/main.go)

Evidence SHA-256: `9bff8760825cd67c73a0414a83dd159d123ce8421e84875c9a47220846894b48`

## Previous HOLLOW review

The private search passes the same lazily allocated scratch through recursion. Direct matching returns the matched value without replacing the scratch. The control observes scratch directly for a direct assignment and checks target-cell identity and retained writes across branches. Resetting the scratch on each recursion failed errorAsTypeSearch_reusesCellDepthFirst.

On Go 1.27.0 darwin/arm64 the shared comparison passed 204,084 profiles, 51,021 per declaration. Sampled trees use PCG seeds (17,0), (103,0), and (2027,0). The independent overlay passed via `go run ./difftest/errors/as/review`. The claim covers projected reflection and delegates in finite acyclic trees with sufficient traversal fuel.

Independent replay on Go 1.27.0 darwin/arm64 passed both registered programs via `go run ./difftest/errors/as/check.go` and `go run ./difftest/errors/as/review/main.go`. 51,021 profiles for the private generic entry point. The control checked a nil scratch cell after a direct match and identical cell identity across nested callbacks. Sampled cases used PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. [Model](../../../lean/GoLean/Errors/As.lean) · [Comparison](../../../difftest/errors/as/check.go) · [Reviewer control](../../../difftest/errors/as/review/main.go)

The registered direct-match theorem is general, while the reuse theorem fixes the shape to a writing parent, one nil child, and a successful child before a panicking sibling. The first-delegation allocation and preservation of the same cell across arbitrary nesting remain unproved. Reinitializing the cell only for a nested multi-child wrapper could pass both registered theorems.

Previous fingerprint: `36400a1774ca5803fdeca3c25e8a9ebbbe88c9334fb9daab6690517228f5b72f`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=errors`. The verdict applies to the recorded scope.
