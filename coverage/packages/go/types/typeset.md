# Independent review of `go/types.typeset`

**Verdict: FAITHFUL**

The retained iterator is invoked with an early stop and again after replacing the saved constraint terms. The second call observes the replacement pair. The model projects callbacks that return a boolean and preserve the term sequence during each invocation.

Pinned Go 1.27.0 and compiled Lean agreed on 600 fixture rows on darwin/arm64. Eleven literal controls passed and rejected eleven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/underlying-sequence/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/underlying-sequence/review`.

Evidence SHA-256: `7759e124bd974a5bfea2d4430020ec0ff41c80214aec4c34a09d96c0ae074b8d`
