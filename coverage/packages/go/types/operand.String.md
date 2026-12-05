# Independent review of `go/types.operand.String`

**Verdict: FAITHFUL**

The pinned method delegates with the default qualifier. The repaired projected-framing theorem independently characterizes expression selection, the mode-dependent type prefix and suffix, and how the output is assembled. It covers the invalid-type and no-expression branches alongside the canonical nil, unknown-mode and nil-receiver laws. Delegated printers and description text stay within the registered projection. [Pinned wrapper](https://github.com/golang/go/blob/go1.27.0/src/go/types/operand.go#L280-L282)

The initial review was HOLLOW because two mutations preserved all eight then-registered proofs. Omitting the invalid-type suffix produced `value` instead of `value with invalid type` on runner row `7 0 2 0 0 0 0 0 0 0`. Omitting the typed fallback expression produced `type` instead of `[]int (type)` on row `3 0 3 0 0 0 0 5 91 93 105 110 116 0 0`. Both mutations now fail the projection bridges used by the registered theorem. The proofs also reject omitting type formatting in constant mode.

The exact comparison passed 66,658 profiles on Go 1.27.0 darwin/arm64, including 6,658 boundaries and 20,000 each from PCG seed pairs (17, 0), (103, 0) and (2027, 0). The independent native control and three Lean rows passed on the repaired evidence.

[Model](../../../../lean/GoLean/Go/Types/OperandString.lean) · [Comparison](../../../../difftest/go/types/operand-string/check.go) · [Independent control](../../../../difftest/go/types/operand-string/review/main.go)

Evidence SHA-256: `6307d131998640f4f3c329119f29049dce790ea76a228de2f013f7da90f0ca7c`
