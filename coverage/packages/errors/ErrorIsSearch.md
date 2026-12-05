# Independent review of `errors.is`

**Verdict: FAITHFUL**

The general step equation checks permitted equality before custom Is, and then models unwrap calls and their panic outcome. A nil single child is skipped. Multiple unwrap children remain in their original order ahead of siblings. Reversing children only at a node with no custom delegate broke the general proof. [Model](../../../lean/GoLean/Errors/Is.lean)

Pinned Go 1.27.0 on darwin/arm64 agreed with the Lean model and flattened preorder oracle on 51,016 profiles per entry point, including 16 fixed inputs and 17,000 per PCG seed (17,0), (103,0), and (2027,0). The registered control passed. The claim assumes finite acyclic nonmutating trees and sufficient traversal fuel, with delegate outcomes supplied to the model. Panic payloads remain outside scope. [Comparison](../../../difftest/errors/is/check.go) · [Reviewer control](../../../difftest/errors/is/review/main.go)

Evidence SHA-256: `72dd5355112ddec7db0eb4becbb133658490efe23bcd5000be2f0c4f41e605cd`

## Previous HOLLOW review

The pinned search compares when allowed, tries custom Is, and traverses single or multiple unwrap nodes. The Lean work list preserves depth-first order across each remaining sibling and filters a nil single child, while retaining nil entries from multiple unwrap. The overlay checks explicit false comparability, a nil single unwrap and a successful descendant before a matching sibling. Reversing the Lean work list to visit siblings before children failed the branch theorem.

Ran `make diff TARGET=errors PACKAGE=errors SYMBOL=is` on Go 1.27.0 darwin/arm64. The shared comparison checks 51,016 profiles per entry point, including 16 boundary cases and 17,000 trees per PCG seed (17,0), (103,0), and (2027,0). The independent overlay checks the direct pinned entry points and observes delegate order, nil handling, and short-circuiting. Run `go run ./difftest/errors/is/review/main.go`.

The abstraction assumes finite, acyclic, nonmutating unfoldings, and observes panic without modeling its payload.

Independent replay on Go 1.27.0 darwin/arm64 passed both registered programs via `go run ./difftest/errors/is/check.go` and `go run ./difftest/errors/is/review/main.go`. 51,016 profiles for the private entry point. The control exercised the explicit comparability flag and a nested match before a matching sibling. Sampled cases used PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. [Model](../../../lean/GoLean/Errors/Is.lean) · [Comparison](../../../difftest/errors/is/check.go) · [Reviewer control](../../../difftest/errors/is/review/main.go)

The equality and custom-panic theorems are general for their respective branches. The multi-child theorem is restricted to a present node with a custom delegate returning false. The single-child theorem covers one nil child projection. The claim also needs the traversal equation for absent custom delegates, nonnil single children, and immediate termination on equality or unwrap panic. Reversing children only at a node with no custom delegate could preserve all registered conclusions.

Previous fingerprint: `926ad9d9abc9d467d734f2a4940c115e62244f2b9527d05fd979e4fb96dee4f9`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=errors`. The verdict applies to the recorded scope.
