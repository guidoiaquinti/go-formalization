# Independent review of `go/doc.reader.filterParamList`

**Verdict: FAITHFUL**

Evidence SHA-256: `f4abb045b2f73195198c669066c4f82dc968d4828f6bd1b99dbb38df6dfc3b74`

Pinned Go walks parameter fields in encounter order and delegates type filtering with a nil parent. The Lean proofs characterize ordered dispatch, the nil cases, and retention of state when a field or delegate panics. The model projects filterType as a state transition. The Go fixture compares actual AST effects.

The comparison passed 60,012 profiles on Go 1.27.0, Darwin arm64, including 12 fixed profiles and 20,000 per PCG seed pair (17,0), (2718,0), and (65537,0). The reviewer control verified that a nil middle field stops traversal after effects on the first field and before effects on the last. It rejected skipping the nil field. Panic payloads and mutation of the outer field slice from inside a delegate are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/FilterParamList.lean) · [Comparison](../../../../difftest/go/doc/filter-param-list/check.go) · [Control](../../../../difftest/go/doc/filter-param-list/review/main.go)
