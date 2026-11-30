# Independent review of `go/types.termlist.supersetOf`

**Verdict: FAITHFUL**

Literal controls distinguish an empty list and a populated list when probing with the nil term, and verify the probe for a broader tilde term against exact terms.

Pinned Go 1.27.0 and compiled Lean agreed on 32,262 fixture rows on darwin/arm64. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/term-list/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/term-list/review`.

Evidence SHA-256: `47b08c400554fb7cd5dd202b81934196f59d86df1f89b344a01c856555acf8f7`
