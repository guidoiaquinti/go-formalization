# Independent review of `go/types.operandTypes`

**Verdict: FAITHFUL**

The pinned helper returns an untouched nil result slice for either empty input form. For a populated input, it appends the stored type interfaces in order without dropping nil values or normalizing equal but distinct type objects. A nil operand pointer panics. The Lean equations cover empty input, arbitrary nonempty type lists in their original order, and a nil operand after any prefix. Reversing the projection or skipping a nil operand failed the kernel check. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/assignments.go#L281-L286) · [Lean model](../../../../lean/GoLean/Go/Types/OperandTypes.lean)

The Go 1.27.0 darwin/arm64 exact comparison passed 61,112 profiles, including 1,112 deterministic cases and 20,000 each from PCG seed pairs `(17,0)`, `(103,0)`, and `(2027,0)`. The independent native control checks nil and nonnil empty inputs, an ordered sequence containing nil and typed-nil type interfaces, distinct but identical pointer types, an alias, repeated identity, and a nil operand after a present prefix. Five fixed Lean rows passed. [Comparison](../../../../difftest/go/types/operand-types/check.go) · [Reviewer control](../../../../difftest/go/types/operand-types/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=operandTypes
```

Evidence SHA-256: `e22b3e39b575b893804809628e368312675e3109a36f4282a652561bc359a7e6`
