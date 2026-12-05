# Independent review of `runtime.printsp`

**Verdict: FAITHFUL**

Evidence SHA-256: `56c43c5e347185a7be24dd44fbdf4182bec8cb63c1dcba6e8b407a74d5747039`

The pinned helper passes one ASCII space to the runtime writer. The Lean equations prove that a full goroutine-local buffer is preserved and a buffer with space gains exactly one ASCII space after its existing bytes. The exact Go bridge checks the resulting buffer. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/runtime/print.go#L89-L111) · [Lean model](../../../lean/GoLean/Runtime/PrintSpace.lean) · [Comparison](../../../difftest/runtime/print-space/check.go)

The exact check passed four deterministic profiles on Go 1.27.0 Darwin arm64. The independent Go control checks four inputs including a prefix with malformed UTF-8 and NUL, a prefix already ending in a space, and zero spare capacity. Omitting the space or writing a newline each fails three control cases. Stderr routing and panic-time logging are outside scope. [Control](../../../difftest/runtime/print-space/review/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=printsp
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/print-space/review
```
