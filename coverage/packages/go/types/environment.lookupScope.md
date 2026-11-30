# Independent review of `go/types.environment.lookupScope`

**Verdict: FAITHFUL**

The parent at the exact expression position is visible through a later child binding. The controls also check position-free lookup and exhaustion. Exact native identities distinguish the scope found from the stored object parent.

Pinned Go 1.27.0 and compiled Lean agreed on 490 exhaustive fixture rows on darwin/arm64 across five declarations. Thirteen literal controls passed and rejected thirteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/checker-scopes/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-scopes/review`.

Evidence SHA-256: `07df64ce3ecffdeb0763cd6c94897a8721755ff471b0acdb52b4d9c9564c0ccf`
