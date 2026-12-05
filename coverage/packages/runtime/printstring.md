# Independent review of `runtime.printstring`

**Verdict: FAITHFUL**

Evidence SHA-256: `103a6c2aaba5acd27d9db2b7752dffad6b3e7d34194dab4bb42bca70fff37e4d`

The pinned source sends the string's raw bytes to the runtime writer. With enough buffer space, the output is byte-for-byte identical, including NUL and malformed UTF-8. The Lean theorem proves this identity for every modeled byte list. The Go comparison captures the exact declaration's output. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/runtime/print.go#L264-L266) · [Lean model](../../../lean/GoLean/Runtime/PrintString.lean) · [Comparison](../../../difftest/runtime/print-string/check.go)

The exact check passed 60,262 cases on Go 1.27.0 Darwin arm64. PCG pairs were (17, 0), (103, 0), and (2027, 0). The independent Go control checks five inputs spanning empty strings, embedded NUL, valid multibyte text, and malformed bytes. Repairing UTF-8 and truncating at NUL each fail two cases. Buffer truncation, stderr routing, and panic-time logging are outside scope. [Control](../../../difftest/runtime/print-string/review/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=printstring
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/print-string/review
```
