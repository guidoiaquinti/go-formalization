# Independent review of `go/doc.filterExprList`

**Verdict: FAITHFUL**

Evidence SHA-256: `0276f9ccbdfe2b588bbd41d4b2a91741a55fb634efc146bf108f6cee18d8e401`

The Lean proofs cover stable outer compaction and skipping the value of a rejected key. The independent native control checked exact callbacks, aliasing and capacity, preservation of a dropped subtree, and recursive filtering of an accepted subtree. A pinned-Go source mutation skipping recursion when export was false failed the callback trace assertion.

The scoped comparison passed 51,012 profiles on Go 1.27.0, macOS/arm64, including 12 fixed cases and 51,000 sampled profiles from PCG seeds 17, 103, and 2027, stream 0. Recursive composite semantics are delegated. Shared AST subtrees, panic values, allocation, and concurrency are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/FilterExprList.lean) · [Comparison](../../../../difftest/go/doc/filter-expr-list/check.go) · [Reviewer control](../../../../difftest/go/doc/filter-expr-list/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=filterExprList
```
