# Independent review of `go/types.isInterfacePtr`

**Verdict: FAITHFUL**

The controls distinguish a typed-nil pointer from an actual pointer with nil base. A pointer to a typed-nil interface and one to an alias of an interface-constrained type parameter both report true.

Pinned Go 1.27.0 and compiled Lean agreed on 28 exhaustive fixture rows on darwin/arm64 across three declarations. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/interface-projection/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/interface-projection/review`.

Evidence SHA-256: `98e930de7daed967ae5f50b11e139bdc9d706534cc654735072a0553b8113d58`
