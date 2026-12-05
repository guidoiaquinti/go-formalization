# Independent review of `go/types.operand.isNil`

**Verdict: FAITHFUL**

The pinned go/types branch requires both value mode and identity with the canonical untyped-nil descriptor. The registered equations specify the two conditions independently for arbitrary mode and identity class, and classify the nil receiver panic. The native control changes one field at a time on the same operand, checking the canonical descriptor, a copied descriptor, and the nilvalue mode used by the separate types2 branch. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/operand.go#L314-L320)

The exact comparison passed 1,793 deterministic profiles on Go 1.27.0 darwin/arm64. The independent native control and four Lean rows passed. Removing either conjunct failed `exactIdentity`. Without the rejected proof, the mode-only mutation returned true for `7 0` and the identity-only mutation returned true for `8 1`. Both control rows expect false.

[Model](../../../../lean/GoLean/Go/Types/OperandIsNil.lean) · [Comparison](../../../../difftest/go/types/operand-is-nil/check.go) · [Independent control](../../../../difftest/go/types/operand-is-nil/review/main.go)

Evidence SHA-256: `a5cd3a74fa1cc71b104f4e2f30398fb5269e3575050e9dfd1e6ece950d7340e8`
