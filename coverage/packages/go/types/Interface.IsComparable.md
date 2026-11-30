# Independent review of `go/types.Interface.IsComparable`

**Verdict: FAITHFUL**

The controls distinguish an empty term intersection from an interface that has an inherited method list and a comparable type term.

Pinned Go 1.27.0 and compiled Lean agreed on 952 exhaustive fixture rows on darwin/arm64 across nine declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/interface-methods/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/interface-methods/review`.

Evidence SHA-256: `78665e06e6f862479e284ea82d6ad4a3ec6d5b8a19bd213ec6acd9eaeb5a399a`
