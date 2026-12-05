# Independent review of `runtime.printfloat32`

**Verdict: FAITHFUL**

Evidence SHA-256: `f9dffd9dfb5e8171baad3603862cb8008370f88f70bb212546ab686e501a23ed`

The pinned source dispatches to shortest general formatting with a 32-bit precision argument after widening the value. The Lean dispatch equation selects the binary32 formatter and its other theorems check signed zero, infinities, representative NaN carriers, and a finite precision witness. The Go comparison checks emitted bytes from the exact entry point. The underlying shortest-decimal formatter has its own comparison evidence. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/runtime/print.go#L136-L139) · [Lean model](../../../lean/GoLean/Runtime/PrintFloat32.lean) · [Comparison](../../../difftest/runtime/print-float32/check.go)

The exact check passed 62,572 cases on Go 1.27.0 Darwin arm64. PCG pairs were (17, 0), (103, 0), and (2027, 0). The independent Go control checks eight literal outputs, including negative zero, minimum subnormal, maximum finite value, infinities, and NaN. The finite value 1.0000001 in binary32 distinguishes using binary64 formatting after widening. Stderr routing and panic-time logging are outside scope. [Control](../../../difftest/runtime/print-float32/review/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=printfloat32
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/print-float32/review
```
