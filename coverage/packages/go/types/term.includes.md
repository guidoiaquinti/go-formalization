# Independent review of `go/types.term.includes`

**Verdict: FAITHFUL**

Controls distinguish the exact named type from its underlying int and the opposite membership direction with a tilde int. The native receipt also checks empty and universe semantics.

Pinned Go 1.27.0 and compiled Lean agreed on 8,748 exhaustive fixture rows on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/term-algebra/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/term-algebra/review`.

Evidence SHA-256: `af4d9be77cd1a778a855a93edf554e74aa3afcb91fbe8397a9435cb660abb4bb`
