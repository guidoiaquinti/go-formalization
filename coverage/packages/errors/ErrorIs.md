# Independent review of `errors.Is`

**Verdict: FAITHFUL**

The four nil-interface cases establish the public short circuit without equality or delegate calls. With both interfaces present the wrapper dispatches to the private search with the supplied comparability flag. The native public fixture exercises the actual dynamic type check. Removing the nil-root guard broke the general proof. [Model](../../../lean/GoLean/Errors/Is.lean)

Pinned Go 1.27.0 on darwin/arm64 agreed with the Lean model and flattened preorder oracle on 51,016 profiles per entry point, including 16 fixed inputs and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The registered control passed. The claim assumes finite acyclic nonmutating trees and sufficient traversal fuel, with delegate outcomes supplied to the model. Panic payloads remain outside scope. [Comparison](../../../difftest/errors/is/check.go) · [Reviewer control](../../../difftest/errors/is/review/main.go)

Evidence SHA-256: `1607aa9daf6bda210909ec8861f81b7b8b9a08094993b4e7d0d1146878d985dd`

## Previous HOLLOW review

The pinned public wrapper short-circuits when either interface is nil, then derives the comparability flag from the target dynamic type. The Lean theorem on nil target demonstrates that no comparison or method runs. A control tests nil-target bypass and identity equality before either method; another calls the same node through the private entry with a false comparability flag to distinguish the wrapper behavior. Removing the target-nil branch from the Lean model failed the nil-target theorem.

Ran `make diff TARGET=errors PACKAGE=errors SYMBOL=Is` on Go 1.27.0 darwin/arm64. The shared comparison checks 51,016 profiles per entry point, including 16 boundary cases and 17,000 trees per PCG seed (17,0), (103,0), and (2027,0). The independent overlay checks the direct pinned entry points and observes delegate order, nil handling, and short-circuiting. Run `go run ./difftest/errors/is/review/main.go`.

The abstraction assumes finite, acyclic, nonmutating unfoldings, and observes panic without modeling its payload.

Independent replay on Go 1.27.0 darwin/arm64 passed both registered programs via `go run ./difftest/errors/is/check.go` and `go run ./difftest/errors/is/review/main.go`. 51,016 profiles for the public entry point. The control exercised nil-target bypass and a zero-length delegate trace after identity equality. Sampled cases used PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. [Model](../../../lean/GoLean/Errors/Is.lean) · [Comparison](../../../difftest/errors/is/check.go) · [Reviewer control](../../../difftest/errors/is/review/main.go)

The registered theorems cover two nil-target cases and one false-comparability branch with a custom match. They leave the general public-to-private dispatch and the nil-root, nonnil-target short circuit unproved. A model that mishandles nil roots only when the target is present could preserve the registered conclusions.

Previous fingerprint: `9fc781af53a24886cc30a63aae79c14cc8e042e26babb870afdb99ef228865e5`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=errors`. The verdict applies to the recorded scope.
