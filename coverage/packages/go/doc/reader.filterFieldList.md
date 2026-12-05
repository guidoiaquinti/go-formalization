# Independent review of `go/doc.reader.filterFieldList`

**Verdict: FAITHFUL**

Evidence SHA-256: `e3142d0bb7bc0bc0a21adda203b115ec35833949bf1187079645644961ec36ba`

Pinned Go records anonymous fields, filters named identifiers and recursively filters retained types. It writes surviving fields into the backing slice in encounter order and updates the slice header only on normal completion. The Lean proofs characterize those transitions with stateful delegates for recursive filtering and registration. The native oracle observes the actual reader and AST effects.

The comparison passed 60,012 profiles on Go 1.27.0, Darwin arm64, including 12 fixed profiles and 20,000 per PCG seed pair (17,0), (2718,0), and (65537,0). The reviewer control checked that a nil trailing field leaves earlier name and backing writes visible and the outer length unchanged. It rejected staging writes in a copied slice. Shared mutable field occurrences, allocation failure and panic payload are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/FilterFieldList.lean) · [Comparison](../../../../difftest/go/doc/filter-field-list/check.go) · [Control](../../../../difftest/go/doc/filter-field-list/review/main.go)
