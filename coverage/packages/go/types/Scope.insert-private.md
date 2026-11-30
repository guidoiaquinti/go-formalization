# Independent review of `go/types.Scope.insert`

**Verdict: FAITHFUL**

Literal controls exercise map allocation and replacing a pending lazy slot with an explicit nil binding while preserving an unrelated object. The native fixture checks exact object pointers and callback count.

Pinned Go 1.27.0 and compiled Lean agreed on 520 exhaustive fixture rows on darwin/arm64 across four declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/scope-lookup/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/scope-lookup/review`.

Evidence SHA-256: `703aaf504e5d1240c1694ad37c2131f8201f7f9f4a751d93817b75e4c8be3dfa`
