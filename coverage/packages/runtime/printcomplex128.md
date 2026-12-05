# Independent review of `runtime.printcomplex128`

**Verdict: FAITHFUL**

Evidence SHA-256: `0f82ee03cda80e074bc5093e604ad4fea6be151d44aa80cfdfc0a4c6504d733a`

The pinned wrapper dispatches to shortest general complex formatting with a 128-bit complex width. The Lean equations establish that dispatch and the separator rule for either signed or unsigned imaginary text. They also specify the output when the imaginary component is negative zero. The Go comparison observes the emitted bytes of the exact wrapper. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/runtime/print.go#L144-L147) · [Lean model](../../../lean/GoLean/Runtime/PrintComplex128.lean) · [Comparison](../../../difftest/runtime/print-complex128/check.go)

The exact check passed 60,225 cases on Go 1.27.0 Darwin arm64. PCG pairs were (17, 0), (103, 0), and (2027, 0). The independent Go control checks eight literal outputs, including both imaginary signs, negative zero, infinities, NaN and a finite binary64 precision witness. Always inserting a plus would fail the signed imaginary cases, and dropping it would fail unsigned text such as NaN. Stderr routing and panic-time logging are outside scope. [Control](../../../difftest/runtime/print-complex128/review/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=printcomplex128
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/print-complex128/review
```
