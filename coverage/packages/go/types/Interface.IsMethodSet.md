# Independent review of `go/types.Interface.IsMethodSet`

**Verdict: FAITHFUL**

The pure comparable restriction requires a type-set condition beyond methods and fails the predicate.

Pinned Go 1.27.0 and compiled Lean agreed on 952 exhaustive fixture rows on darwin/arm64 across nine declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/interface-methods/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/interface-methods/review`.

Evidence SHA-256: `40960bf5583410a417e77244465812a1bbf52952fabe29de57afa0cc5ddf25c9`
