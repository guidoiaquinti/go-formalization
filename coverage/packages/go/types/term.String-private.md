# Independent review of `go/types.term.String`

**Verdict: FAITHFUL**

Literal controls check the empty and universe glyphs, including the universe with its tilde bit set, and preserve the delegated spellings of byte, named, and pointer terms.

Pinned Go 1.27.0 and compiled Lean agreed on 8,748 exhaustive fixture rows on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/term-algebra/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/term-algebra/review`.

Evidence SHA-256: `c6a44af5b82197cc46eb81af37a7b388cd66a3a69189f7b0d97e3475bfdc62c9`
