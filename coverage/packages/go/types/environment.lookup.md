# Independent review of `go/types.environment.lookup`

**Verdict: FAITHFUL**

The object-only receipt follows the same parent boundary and returns nil after exhaustion. Native checks the exact object pointer against the scope-and-object result.

Pinned Go 1.27.0 and compiled Lean agreed on 490 exhaustive fixture rows on darwin/arm64 across five declarations. Thirteen literal controls passed and rejected thirteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/checker-scopes/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-scopes/review`.

Evidence SHA-256: `9734990dd8b8d51af97888405ba84608e3c6617c623d4359dd1cf9cf02fe4bc8`
