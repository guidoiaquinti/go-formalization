# Independent review of `go/types.Checker.recordCommaOkTypes`

**Verdict: FAITHFUL**

Evidence SHA-256: `e5e941ae3b0c20ba11c3666ba55144ac1393f0edf247c9b45d2884b607ea1864`

For ordinary two-result Boolean expressions, the pinned checker replaces the type on every existing expression record along the parenthesis chain. Each new tuple contains the two assigned result types, with both locals at that node's source position. The Lean head and unrelated rules determine the update inductively for the full input list and preserve the mode and value in each record. The remaining rules preserve invalid and disabled inputs. The Go fixture separately checks tuple identity and local metadata. [Pinned recording code](https://github.com/golang/go/blob/go1.27.0/src/go/types/recording.go#L95-L124) · [Lean model](../../../../lean/GoLean/Go/Types/CheckerRecordCommaOk.lean)

The exact comparison passed 576 deterministic profiles. Four independently specified witnesses cover a plain map index, two nested parentheses around a receive with named result types, an invalid first result from an assertion, and a disabled map. The control rejected two rebuilt runners. One reused the outer source position for interior nodes. The other rewrote an invalid assertion result. The restored runner passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. [Go comparison](../../../../difftest/go/types/checker-record-comma-ok/check.go) · [Reviewer control](../../../../difftest/go/types/checker-record-comma-ok/review/main.go)

The scope requires previously recorded types on the expression chain. The Go assertion for absent records, comma-error operands, and general assignment are outside the claim.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.recordCommaOkTypes
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-record-comma-ok/review
```
