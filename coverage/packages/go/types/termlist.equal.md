# Independent review of `go/types.termlist.equal`

**Verdict: FAITHFUL**

The controls distinguish equal sets in reversed order and sets whose multiplicities differ. Exact term identity does not affect set equality.

Pinned Go 1.27.0 and compiled Lean agreed on 32,262 fixture rows on darwin/arm64. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/term-list/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/term-list/review`.

Evidence SHA-256: `75451f427c7849128923dad0cc092282611854878d794bb392e4ffe15e4e66db`
