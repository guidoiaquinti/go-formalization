# Independent review of `go/types.Checker.updateExprVal`

**Verdict: FAITHFUL**

Evidence SHA-256: `fc872e44d430e44153fae187eb51b633049057562f6fe53d31a7d216b1a74db2`

The pinned checker looks up the exact AST node in its untyped cache and replaces only the stored value when the lookup succeeds. The model's theorems establish replacement at the matching entry and preservation of unrelated, missing, and uninitialized entries. The Go comparison additionally asserts that the published typed map is untouched. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/expr.go#L374-L380) · [Lean model](../../../lean/GoLean/Go/Types/CheckerUpdateExprValue.lean) · [Comparison](../../../difftest/go/types/checker-update-expr-value/check.go)

The exact check passed 735 deterministic profiles on Go 1.27.0 Darwin arm64. The independent Go control attempts updates on an uninitialized cache and on an absent identifier, then updates a present identifier to a new constant and to nil. Three distinct nodes have identical spelling, and the control guards the original metadata and published typed value. A spelling-keyed implementation or a write that rebuilt the cache entry without preserving its metadata would fail these checks. Constant evaluation is outside scope. [Control](../../../difftest/go/types/checker-update-expr-value/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.updateExprVal
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/checker-update-expr-value/review
```
