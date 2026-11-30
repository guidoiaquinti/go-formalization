# Independent review of `cmd/compile/internal/syntax.UnpackListExpr`

**Verdict: FAITHFUL**

Evidence SHA-256: `d9fa7c07983e172f611bf696aec34a914d9ae7c99c7b9633e4e1a002e41a4894`

The type switch returns nil for a nil interface, the existing ElemList for a live list and a new singleton for every other expression. Capacity distinguishes nil and nonnil empty lists. The direct native overlay also checks backing identity where capacity is positive. Clipping list capacity to its length disagreed with two of fifteen fixtures.

Pinned Go 1.27.0 on darwin/arm64 and Lean 4.35.0 agreed on 4,896 fixed and 60,000 sampled expression shapes using seeds 17, 2718 and 65537. The model covers finite acyclic shapes, expression identity, representative typed-nil nodes and panic occurrence.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/expr-shape/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/expr-shape/review/main.go
```
