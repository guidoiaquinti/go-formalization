# Independent review of `runtime.printhexopts`

**Verdict: FAITHFUL**

Evidence SHA-256: `1f3fe98cdc5a5e7e23bc7eae899e97e3394ff8ca005c0ff2cd664e1644f0e52a`

The pinned formatter writes lowercase base-16 digits, pads to at least the requested digit width, and adds the optional prefix separately. The Lean equations establish the prefix, minimum width relative to the natural digit count, single-digit alphabet, and padded unsigned maximum. The Go comparison uses independent hexadecimal formatting and captures the actual output. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/runtime/print.go#L188-L205) · [Lean model](../../../lean/GoLean/Runtime/PrintHexOptions.lean) · [Comparison](../../../difftest/runtime/print-hex-options/check.go)

The exact check passed 61,152 cases on Go 1.27.0 Darwin arm64. PCG pairs were (17, 0), (103, 0), and (2027, 0). The independent Go control checks eight literal outputs, including negative width, untruncated values, the unsigned maximum with padding, and width 98 with a prefix. Counting the prefix toward the minimum width would fail the padded cases, and uppercase digits would fail the single-digit alphabet case. Larger widths and process-level logging are outside scope. [Control](../../../difftest/runtime/print-hex-options/review/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=printhexopts
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/print-hex-options/review
```
