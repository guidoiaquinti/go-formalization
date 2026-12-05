# Independent review of `runtime.printuint`

**Verdict: FAITHFUL**

Evidence SHA-256: `c19441bf413f3fb2a605f513875e07d17f12da196b7bfb497c1f66137bfd3bec`

The pinned source formats a uint64 into a 20-byte buffer and writes only the populated suffix. Lean uses the same bounded decimal projection, proves each single digit and the exact maximum, and is compared with native emitted bytes. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/runtime/print.go#L157-L165) · [Lean model](../../../lean/GoLean/Runtime/PrintUint.lean) · [Comparison](../../../difftest/runtime/print-uint/check.go)

The exact check passed 60,574 cases on Go 1.27.0 Darwin arm64. PCG pairs were (17, 0), (103, 0), and (2027, 0). The independent Go control checks eight literal outputs, including both sides of the signed boundary, the first 20-digit value, and the unsigned maximum. Converting to int64 before formatting fails four cases. Stderr routing and panic-time logging are outside scope. [Control](../../../difftest/runtime/print-uint/review/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=printuint
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/print-uint/review
```
