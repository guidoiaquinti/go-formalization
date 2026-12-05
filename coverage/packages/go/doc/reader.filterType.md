# Independent review of `go/doc.reader.filterType`

**Verdict: FAITHFUL**

Evidence SHA-256: `db270d9649fd65e2bb1465bbd0f22d8736a344e14d900b9d7837f36e2cbe069f`

Pinned Go dispatches by AST form and resets the parent on recursive descent. It traverses map operands in key/value order and marks a struct or interface incomplete after successful field removal. The Lean proofs characterize dispatch, state threading and propagation of a delegated panic. Field-list filtering is a stateful projection and the native fixture exercises real ASTs.

The comparison passed 60,012 profiles on Go 1.27.0, Darwin arm64, including 12 fixed profiles and 20,000 per PCG seed pair (17,0), (2718,0), and (65537,0). The reviewer control verified that a key struct is marked incomplete before a typed-nil map value panics. It rejected processing the value first. Cyclic ASTs, allocation failure and panic payload are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/FilterType.lean) · [Comparison](../../../../difftest/go/doc/filter-type/check.go) · [Control](../../../../difftest/go/doc/filter-type/review/main.go)
