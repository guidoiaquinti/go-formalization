# Independent review of `go/types.Checker.exclude`

**Verdict: FAITHFUL**

Evidence SHA-256: `693b0f9d424bdebdaf6486f933676d3184a5d998e0a9c8bbf3154a773596b1c1`

The pinned checker tests the current operand mode against the supplied mask. A selected no-value mode uses a different message when the mask excludes type expressions. The builtin and type-expression modes each have their own diagnostic. The model preserves these choices and makes invalidation a mode-only update. The payload theorem is polymorphic. The executable compares mode and diagnostics, and the direct Go fixture separately checks that type, expression, constant value, and builtin identity are preserved. [Pinned Go implementation](https://github.com/golang/go/blob/go1.27.0/src/go/types/expr.go#L1351-L1375) · [Lean model](../../../lean/GoLean/Go/Types/CheckerExclude.lean)

The differential check covers 360 deterministic inputs over the eight supported masks. It compares operand mode, diagnostic code and message category, and position. The independent control checks 14 fixed outcomes. A rebuilt runner ignoring the builtin bit kept mode `2` instead of returning `0:builtin@7`. A second variant ignoring the type bit for no-value operands returned `0:value-or-type@2` instead of `0:value@2`. Both variants failed the control. [Go fixture](../../../difftest/go/types/checker-exclude/testdata/checker_exclude_test.go) · [Reviewer control](../../../difftest/go/types/checker-exclude/review/main.go)

The exact check and restored-runner control passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The verdict applies to the three supported bits and the resolved operand forms under test. Unsupported bits and cgo remain outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.exclude
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-exclude/review
```
