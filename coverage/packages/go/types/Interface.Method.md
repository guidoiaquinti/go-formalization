# Independent review of `go/types.Interface.Method`

**Verdict: FAITHFUL**

The literal first index returns the inherited method pointer and the first index beyond the method count panics.

Pinned Go 1.27.0 and compiled Lean agreed on 952 exhaustive fixture rows on darwin/arm64 across nine declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/interface-methods/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/interface-methods/review`.

Evidence SHA-256: `e8f72cc135fa249bbbeda6e2e91b59e7143d313c7d35177ca2a65e8198a20c03`
