# Independent review of `go/types.operand.isValid`

**Verdict: FAITHFUL**

The pinned method tests the stored byte against the zero invalid sentinel and panics on a typed nil receiver. The Lean theorem covers all stored bytes and the nil case. Rejecting nonzero values past the largest named mode fails the Lean theorem and disagrees on three independent witnesses. The exact panic message is outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/operand.go#L75-L77) · [Lean model](../../../../lean/GoLean/Go/Types/OperandMode.lean)

The Go 1.27.0 darwin/arm64 comparison passed all 256 stored byte values and the typed nil receiver, with no seeds. The independent shared control passed eight witnesses per method, including the zero sentinel, named modes, values outside the named range, and typed nil. Populated expression, type, and constant fields leave the byte-based result intact. [Comparison](../../../../difftest/go/types/operand-mode/check.go) · [Reviewer control](../../../../difftest/go/types/operand-mode/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=operand.isValid
```

Evidence SHA-256: `46800809a3ef6dbf399ea995f8502fef9eea3c0988fb629fbfb6e46e886e8f6a`
