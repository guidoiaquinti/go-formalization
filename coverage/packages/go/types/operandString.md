# Independent review of `go/types.operandString`

**Verdict: FAITHFUL**

The pinned go/types function routes qualifier-dependent printing through type and constraint descriptions, while the expression and other diagnostic fields follow the original formatting rules. The four registered equations distinguish absent qualifiers, typed and non-typed projections, and nil operands. For the typed branch, both qualified texts replace their corresponding fields without changing the enclosing description. The projected-framing theorem in the imported formatter fixes how those fields appear and when supplied type text is suppressed. Native checks observe actual qualifier calls and order. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/operand.go#L129-L246)

The exact comparison passed 25,601 deterministic profiles on Go 1.27.0 darwin/arm64. The independent native control and four Lean rows passed, covering qualified named type text, a fallback type expression, suppression by an explicit expression, and a qualified constraint. Both dropping type qualification and dropping constraint qualification failed `qualifiedTypeProjection`. With that rejected proof removed, the respective mutations produced `example.test/p.Key (type)` instead of `visible.Key (type)` and `value of type T constrained by example.test/p.Limit` instead of `value of type T constrained by visible.Limit`.

[Model](../../../../lean/GoLean/Go/Types/QualifiedOperandString.lean) · [Comparison](../../../../difftest/go/types/qualified-operand-string/check.go) · [Independent control](../../../../difftest/go/types/qualified-operand-string/review/main.go)

Evidence SHA-256: `9ade4d564c409542bbae984a73972bda187bfe37b2277686c18bf2cd9cf22764`
