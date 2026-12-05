# Independent review of `go/types.dddErrPos`

**Verdict: FAITHFUL**

The pinned helper wraps `call.Ellipsis` in `atPos`. That positioner gives the same start, position, and end, including `NoPos` for a parsed call without an ellipsis. The two Lean equations characterize the returned position and point span for every modeled input. [Pinned Go helper](https://github.com/golang/go/blob/go1.27.0/src/go/types/util.go#L34) · [Lean model](../../../../lean/GoLean/Go/Types/DddErrPos.lean)

The differential check passed all 120 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The independent control checked three fixed positions, including a separated ellipsis token, an absent ellipsis, and a parsed invalid builtin call producing an `InvalidDotDotDot` point diagnostic. A mutant that advanced the span end returned `14:14:15` instead of `14:14:14`. A mutant that replaced `NoPos` with position one returned `1:1:1` instead of `0:0:0`. The kernel equations and the control rejected both mutants. The restored model passed all control cases. [Go comparison](../../../../difftest/go/types/ddd-err-pos/check.go) · [Reviewer control](../../../../difftest/go/types/ddd-err-pos/review/main.go)

Nil or malformed ASTs and unrelated diagnostic formatting are outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=dddErrPos
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/ddd-err-pos/review
```

Evidence SHA-256: `6511403797aeb3bcc7df9156f01d53c5b90b9d937648c5cbe97beabbc85b4d71`
