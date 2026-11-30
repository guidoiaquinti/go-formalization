# Independent review of `go/types.term.union`

**Verdict: FAITHFUL**

Controls distinguish disjoint original operand order, selected broader tilde identity and left-biased ties, including two distinct universe pointers.

Pinned Go 1.27.0 and compiled Lean agreed on 8,748 exhaustive fixture rows on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/term-algebra/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/term-algebra/review`.

Evidence SHA-256: `f5f9235d2b27d0538d20608ea5f434ff5f7def3520ca1c3149e9fd7b2345488c`
