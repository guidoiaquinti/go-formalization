# Independent review of `runtime.printnl`

**Verdict: FAITHFUL**

Evidence SHA-256: `88526a64ebad6b89a6d6e2d9a398b55caaf6cc9a5acaf96b000786658a5ab472`

The pinned method passes exactly one newline byte to the runtime writer. In the registered goroutine-local buffer scope, the writer appends only within capacity. The Lean equations prove that a full buffer retains its prefix and any spare capacity permits one newline without changing the existing bytes. The exact Go bridge observes the resulting buffer. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/runtime/print.go#L113-L115) · [Lean model](../../../lean/GoLean/Runtime/PrintNewline.lean) · [Comparison](../../../difftest/runtime/print-newline/check.go)

The exact check passed four deterministic profiles on Go 1.27.0 Darwin arm64. The independent Go control checks full buffers, including one with no backing bytes, and available capacity with a raw-byte prefix and an existing newline. Unconditional append and replacing the prefix each fail two cases. Stderr routing and panic-time logging remain outside scope. [Control](../../../difftest/runtime/print-newline/review/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=printnl
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/print-newline/review
```
