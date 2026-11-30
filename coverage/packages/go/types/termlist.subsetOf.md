# Independent review of `go/types.termlist.subsetOf`

**Verdict: FAITHFUL**

Literal controls include a list with stored nil entries against an ordinary set and a broader tilde term against a narrower exact list.

Pinned Go 1.27.0 and compiled Lean agreed on 32,262 fixture rows on darwin/arm64. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/term-list/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/term-list/review`.

Evidence SHA-256: `09c8db6cb4821bfd95dac926c18b81cf7dbaada68b1d04ad6dda2eab4bdc95b1`
