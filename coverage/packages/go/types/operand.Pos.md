# Independent review of `go/types.operand.Pos`

**Verdict: FAITHFUL**

The pinned method tests whether the expression interface is nil and otherwise calls its Pos method. It does not branch on the operand mode. The registered equations cover nil receiver panic, a present receiver without an expression, and delegation with either a returned position or a propagated panic. The native control distinguishes a nil expression from a typed-nil expression and a nil operand. It also checks a nonzero position after actual invalidation, a single call per delegate, and preservation of the delegate's panic identity. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/operand.go#L85-L91)

The exact comparison passed 4,354 deterministic profiles on Go 1.27.0 darwin/arm64. The independent native control and five Lean rows passed. Making invalid mode suppress a present callback failed `operandPos_delegates`, as did classifying a delegated panic as a nil-receiver panic.

[Model](../../../../lean/GoLean/Go/Types/OperandPos.lean) · [Comparison](../../../../difftest/go/types/operand-pos/check.go) · [Independent control](../../../../difftest/go/types/operand-pos/review/main.go)

Evidence SHA-256: `3cf8d02cff0e875f8f102a307314b34d8d6d71fdeb2aa8a065d2e0f50b063fac`
