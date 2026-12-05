# Independent review of `go/types.operand.typ`

**Verdict: FAITHFUL**

The pinned method directly returns the stored type interface. The registered equations characterize every operand mode and arbitrary stored identity, and separately cover nil receiver panic. The independent Go control reuses an operand with populated expression and value fields and checks distinct pointers for structurally identical types. It also checks nil and typed-nil type interfaces under ordinary, invalid and unnamed modes. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/operand.go#L71-L73)

The exact comparison passed 3,073 deterministic profiles on Go 1.27.0 darwin/arm64. The independent native control and four Lean rows passed. Treating invalid mode as a panic failed `operandType_stored`. Without that proof, the mutation produced `panic` instead of identity `513` on runner row `0 513`.

[Model](../../../../lean/GoLean/Go/Types/OperandType.lean) · [Comparison](../../../../difftest/go/types/operand-type/check.go) · [Independent control](../../../../difftest/go/types/operand-type/review/main.go)

Evidence SHA-256: `a0275854db76e68c586bef0208fb16c960cd28ca9a6088ce2b566e25e871a07b`
