# Independent review of `go/types.termlist.isEmpty`

**Verdict: FAITHFUL**

Controls distinguish a list of nil terms from nonempty and universe lists.

Pinned Go 1.27.0 and compiled Lean agreed on 32,262 fixture rows on darwin/arm64. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/term-list/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/term-list/review`.

Evidence SHA-256: `62596de8c2de6331b3dec56d2fe42951fead169bb9e931d7a3cd7f9af2fd6b32`
