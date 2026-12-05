# Independent review of `go/types.operand.mode`

**Verdict: FAITHFUL**

The pinned method returns its exact stored byte and panics on a typed nil receiver. The Lean theorem covers all stored bytes and the nil case. Masking off the high bit fails the Lean theorem and disagrees on the two high-bit witnesses. The exact panic message is outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/operand.go#L67-L69) · [Lean model](../../../../lean/GoLean/Go/Types/OperandMode.lean)

The Go 1.27.0 darwin/arm64 comparison passed all 256 stored byte values and the typed nil receiver, with no seeds. The independent shared control passed eight witnesses per method, including the zero sentinel, named modes, values outside the named range, and typed nil. Populated expression, type, and constant fields leave the byte-based result intact. [Comparison](../../../../difftest/go/types/operand-mode/check.go) · [Reviewer control](../../../../difftest/go/types/operand-mode/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=operand.mode
```

Evidence SHA-256: `f483bdb44341d05bbd53c286228d919d1681166891ceb8575b72183f4301181f`
