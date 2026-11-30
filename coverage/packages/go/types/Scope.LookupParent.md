# Independent review of `go/types.Scope.LookupParent`

**Verdict: FAITHFUL**

The position boundary controls distinguish a hidden child declaration from a parent exactly at the query position and verify the position-free child result and an exhausted chain. The fixture checks exact scope and object pointers even when object ownership points elsewhere.

Pinned Go 1.27.0 and compiled Lean agreed on 520 exhaustive fixture rows on darwin/arm64 across four declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/scope-lookup/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/scope-lookup/review`.

Evidence SHA-256: `949f6b34bd79b54715fc05aec31ef31f560cc3e857d9a869c29536ffc8989722`
