# Independent review of `go/types.Checker.indexExpr`

**Verdict: FAITHFUL**

Evidence SHA-256: `977737224a92828dca59eb6f7692ca7db8f8d2f6c291c95f958200be783f1a5b`

The repaired model uses resolved operand type, addressability, element type, static length when known, and typed key information. It computes the result mode before validating ordinary bounds, matches the scoped key conversions for int, byte, bool, and string maps, and reports the appropriate operand or key position. This corresponds to the pinned checker branches for these nongeneric operands and the delegated ordinary index checks. [Pinned Go implementation](https://github.com/golang/go/blob/go1.27.0/src/go/types/index.go#L19-L231) · [Lean model](../../../lean/GoLean/Go/Types/CheckerAccess.lean)

The direct fixture checks 210 index expressions. It covers array and pointer bounds, addressability, dynamic string indexing to byte, integer and constant map key rules, byte overflow, negative slice indexing, and nonindexable inputs. The independent control checks 14 index witnesses. A rebuilt runner with a fixed array length of three accepted `A0[0]` as `var:2` instead of `var:2:bounds@5`. A second variant that used int rules for byte keys accepted `MU[256]` as `map:3` instead of `map:3:overflow@5`. The control rejected both variants. [Go fixture](../../../difftest/go/types/checker-access/testdata/checker_access_test.go) · [Reviewer control](../../../difftest/go/types/checker-access/review/main.go)

The exact check passed 680 shared profiles and the control passed 28 shared witnesses after restoring the runner, on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The verdict covers the resolved ordinary operand and key types in the record. Generic instantiation, malformed syntax, wider integers, and general assignment conversions remain outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.indexExpr
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-access/review
```
