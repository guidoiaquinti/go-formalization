# Independent review of `runtime.printuintptr`

**Verdict: FAITHFUL**

Evidence SHA-256: `01d039c47bd9197ccc6a309c97ad25b3e449559d911f740e3fb061d2f9be585b`

The pinned helper converts the unsigned native word to uint64 and passes it to printhex. The reviewed formatter yields the mandatory prefix and padding, and the Lean equations transfer both properties to this wrapper. The Go comparison uses the exact declaration and a native-width unsigned input without converting a pointer or reading an address. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/runtime/print.go#L260-L262) · [Lean model](../../../lean/GoLean/Runtime/PrintUintptr.lean) · [Comparison](../../../difftest/runtime/print-uintptr/check.go)

The exact check passed 60,576 profiles on Go 1.27.0 Darwin arm64. PCG pairs were (17, 0), (103, 0), and (2027, 0). The independent Go control checks five literal hexadecimal outputs, including zero, a value that exceeds the minimum width, the native maximum, and a narrow call after a wide call. Omitting the prefix, truncating to the minimum width, or reusing the previous width would change those outputs. Locking policy, process routing and panic-time logging are outside scope. [Control](../../../difftest/runtime/print-uintptr/review/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=printuintptr
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/print-uintptr/review
```
