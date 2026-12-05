# Independent review of `go/types.operand.invalidate`

**Verdict: FAITHFUL**

The assignment sets the mode byte to the zero invalid sentinel and preserves the other fields. The Lean theorem fixes the full modeled operand state for every present operand and the panic outcome for a typed nil receiver. Mutations that write a different mode or omit the assignment fail the kernel check. The model abstracts the retained fields as arbitrary metadata. Native checks compare their top-level identities directly. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/operand.go#L79-L81) · [Lean model](../../../../lean/GoLean/Go/Types/OperandInvalidate.lean)

The Go 1.27.0 darwin/arm64 exact comparison passed 513 deterministic profiles, covering all byte modes with zero and populated fields and one typed nil case. The independent Go control applies the method twice to five modes with populated fields and checks a typed nil panic. Setting the mode to no-value and clearing the entire operand were each rejected by ten observations. Five fixed Lean rows passed with distinct metadata tokens. [Comparison](../../../../difftest/go/types/operand-invalidate/check.go) · [Reviewer control](../../../../difftest/go/types/operand-invalidate/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=operand.invalidate
```

Evidence SHA-256: `4f503c12d5a2a183c8e605dfbd33406bae52e5bd2628edd0350d652b8298e860`
