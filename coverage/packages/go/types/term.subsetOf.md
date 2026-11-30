# Independent review of `go/types.term.subsetOf`

**Verdict: FAITHFUL**

Controls distinguish empty and universe and check that an exact named term is contained in a tilde int term while the reverse relation is false.

Pinned Go 1.27.0 and compiled Lean agreed on 8,748 exhaustive fixture rows on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/term-algebra/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/term-algebra/review`.

Evidence SHA-256: `393a7e76d384ace1cf39f9c450d878f4d012444af33ca976bc2e465cea1dd60d`
