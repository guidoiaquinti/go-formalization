# Independent review of `reflect.ValueError.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `8e69ac79772731ad42085f1e48d14a451c6cd729ccfc7949169f373734468434`

The pinned method copies Method into the message and selects the dedicated zero Value wording for kind zero. For every other kind it uses Kind.String. The Lean model states both branches as equations and proves the signed Kind.String fallback for the maximum 32-bit and 64-bit words. Its method text is a Lean String, so the comparison uses valid UTF-8. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L179-L184) · [Lean model](../../../lean/GoLean/Reflect/ValueError.lean) · [Comparison](../../../difftest/reflect/value-error/check.go)

The scoped comparison passed 51,222 profiles on Go 1.27.0 Darwin arm64. It includes 222 fixed rows and 17,000 cases per PCG pair (17, 512), (103, 512), and (2027, 512). The independent control checks five literal messages, including control characters, empty method names, and the unknown maximum native kind. Removing zero handling, trimming methods, and rendering the fallback unsigned fail two, two, and one cases respectively. Native execution was 64-bit. [Control](controls/ValueError.Error/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=ValueError.Error
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/reflect/controls/ValueError.Error
```
