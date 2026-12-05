# Independent review of `go/types.Checker.singleValue`

**Verdict: FAITHFUL**

Evidence SHA-256: `ecc64b9323a34bb4fded0e6714b2c5b653d8f5e3c9530da5521d2e6b4f2ace27`

The pinned checker rejects a computed value with a tuple type in a single-value context. It reports at the operand position and changes the mode to invalid while preserving the type and expression metadata. The model makes those same decisions over ordinary resolved operand modes and tuple shapes. The Go fixture separately checks preservation of the actual operand type, expression, constant, and builtin identity. The Lean preservation theorem quantifies over the payload type. [Pinned Go implementation](https://github.com/golang/go/blob/go1.27.0/src/go/types/expr.go#L1378-L1388) · [Lean model](../../../lean/GoLean/Go/Types/CheckerSingleValue.lean)

The differential check covers 186 deterministic profiles with zero through twelve function results, four parenthesis depths, three offsets, and ordinary operand controls. The independent control checks 13 fixed outcomes. A rebuilt runner treating two-result operands as scalar returned mode `7` instead of `0:multiple@0`. A rebuilt runner setting the diagnostic position to zero produced `0:multiple@0` for the offset-seven input instead of `0:multiple@7`. The control rejected both variants. [Go fixture](../../../difftest/go/types/checker-single-value/testdata/checker_single_value_test.go) · [Reviewer control](../../../difftest/go/types/checker-single-value/review/main.go)

The exact check and restored-runner control passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The verdict applies after expression resolution, with computed tuples of at least two results and the ordinary operand forms in the record. Malformed operands and cgo remain outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.singleValue
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-single-value/review
```
