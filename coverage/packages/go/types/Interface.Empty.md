# Independent review of `go/types.Interface.Empty`

**Verdict: FAITHFUL**

The control tests an interface with no methods and a type term. It remains restricted and therefore nonempty as an interface.

Pinned Go 1.27.0 and compiled Lean agreed on 952 exhaustive fixture rows on darwin/arm64 across nine declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/interface-methods/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/interface-methods/review`.

Evidence SHA-256: `862f1f9efffc0e5a77a10168d597517d10ff0c3bc2709c714a38509007b9391b`
