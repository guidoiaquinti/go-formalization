# Independent review of `go/types.termlist.isAll`

**Verdict: FAITHFUL**

Controls recognize a stored universe even when its tilde flag is set, both as a singleton and beside an ordinary term.

Pinned Go 1.27.0 and compiled Lean agreed on 32,262 fixture rows on darwin/arm64. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/term-list/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/term-list/review`.

Evidence SHA-256: `430a9ecf0083706144bcc93af016615b62e178700defb7a35e1c82a184b96770`
