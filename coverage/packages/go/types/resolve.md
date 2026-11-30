# Independent review of `go/types.resolve`

**Verdict: FAITHFUL**

The controls distinguish successful cached identity, preserving an existing owner, first-call recursive/name/nil/callback failure, and the second-call nil result with no callback retry. The model is scoped to sequential calls.

Pinned Go 1.27.0 and compiled Lean agreed on 520 exhaustive fixture rows on darwin/arm64 across four declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/scope-lookup/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/scope-lookup/review`.

Evidence SHA-256: `aa148e7e1ecb185bdb39d9b80cda92beedbc9098c22827e087b998e08c45ac20`
