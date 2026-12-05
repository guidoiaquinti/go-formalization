# Independent review of `go/types.Checker.isNil`

**Verdict: FAITHFUL**

Evidence SHA-256: `f9c7664dbd355cef99b500f991c80f8cc5ccbba6699e10cbec6fef6134863c94`

The pinned checker strips parentheses, requires identifier syntax, and uses the checker environment to find the first binding visible from the current scope and position. Only a predeclared nil binding produces true. The Lean model performs those decisions over the parsed shape and genuine lexical scope contents supplied by the fixture. The four registered theorems cover parentheses, locality at the declaration boundary, visibility before a later shadow, and non-identifier syntax. [Pinned entry point](https://github.com/golang/go/blob/go1.27.0/src/go/types/stmt.go#L277-L284) · [Pinned scope lookup](https://github.com/golang/go/blob/go1.27.0/src/go/types/check.go#L54-L74) · [Lean model](../../../lean/GoLean/Go/Types/CheckerNil.lean)

The comparison covers 1,715 deterministic inputs from seven actual Go scopes. The independent control checks eight selected witnesses, including five levels of parentheses and nil immediately before and at a local shadow. A rebuilt runner that ignored the position returned false before the local shadow became visible. Both Go and the restored Lean runner returned true. [Go fixture](../../../difftest/go/types/checker-nil/testdata/checker_nil_test.go) · [Reviewer control](../../../difftest/go/types/checker-nil/review/main.go)

Both checks passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Scope construction, import resolution and expression evaluation remain outside the model.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.isNil
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-nil/review
```
