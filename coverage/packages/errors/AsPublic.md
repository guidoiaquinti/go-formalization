# Independent review of `errors.As`

**Verdict: FAITHFUL**

The public theorem covers nil errors before target validation, the projected validation outcomes, and private dispatch with the caller slot for valid targets. The native control observes the real target and validation outcomes. [Model](../../../lean/GoLean/Errors/As.lean)

Pinned Go 1.27.0 on darwin/arm64 agreed with Lean on 51,021 profiles for this entry point, including 21 fixed profiles and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The shared reviewer control passed. The claim covers projected reflection and delegate outcomes on finite acyclic trees with sufficient traversal fuel. The generic native fixture exercises one concrete pointer error type. [Comparison](../../../difftest/errors/as/check.go) · [Reviewer control](../../../difftest/errors/as/review/main.go)

Evidence SHA-256: `c7be38ae3a054e4a4546fb20130a69cddbdf5e2f67c352c633abdef9c64e2691`

## Previous HOLLOW review

The public source checks nil error before inspecting the destination. Otherwise the validation branches run before assignability and delegation. The Lean model treats reflection observations as inputs. The control confirms nil-error bypass, nil-target validation before a custom callback, and direct assignment ahead of a deliberately panicking callback. Changing nil to a panic failed errorAs_nilBeforeValidation.

On Go 1.27.0 darwin/arm64 the shared comparison passed 204,084 profiles, 51,021 per declaration. Sampled trees use PCG seeds (17,0), (103,0), and (2027,0). The independent overlay passed via `go run ./difftest/errors/as/review`. The claim covers projected reflection and delegates in finite acyclic trees with sufficient traversal fuel.

Independent replay on Go 1.27.0 darwin/arm64 passed both registered programs via `go run ./difftest/errors/as/check.go` and `go run ./difftest/errors/as/review/main.go`. 51,021 profiles for the public entry point. The control required nil-input bypass and validated a nil target before invoking a deliberately panicking delegate. Sampled cases used PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. [Model](../../../lean/GoLean/Errors/As.lean) · [Comparison](../../../difftest/errors/as/check.go) · [Reviewer control](../../../difftest/errors/as/review/main.go)

The two theorems check precedence of the nil guard and target validation on selected root shapes. They do not prove that valid inputs delegate to a search preserving pre-order and selecting the first match. Replacing the result of the search with false only when validation succeeds would preserve both registered theorems.

Previous fingerprint: `eada357fc3ba6243de205529d914838791626beb5bde63b35bb166d0ba4f5848`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=errors`. The verdict applies to the recorded scope.
