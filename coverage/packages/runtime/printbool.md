# Independent review of `runtime.printbool`

**Verdict: FAITHFUL**

Evidence SHA-256: `687b7112852ddc40d854b1639daba80c37462544dcd6e37cf6f9cdea374ad731`

The pinned source chooses between the literal strings true and false and emits that string. The Lean model proves the exact output for each Boolean, and the same-package Go comparison captures the actual bytes. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/runtime/print.go) · [Lean model](../../../lean/GoLean/Runtime/PrintBool.lean) · [Comparison](../../../difftest/runtime/print-bool/check.go)

The exact check passed both possible inputs on Go 1.27.0 Darwin arm64. The independent Go control calls true, false, and true in sequence and expects exactly the corresponding lowercase bytes. Printing constant false fails two observations, and adding a newline fails all three. Stderr routing and panic-time logging are outside scope. [Control](../../../difftest/runtime/print-bool/review/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=printbool
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/print-bool/review
```
