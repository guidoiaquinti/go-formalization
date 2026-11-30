# Independent review of `go/types.term.equal`

**Verdict: FAITHFUL**

The controls verify two differently spelled but identical types, byte and uint8, plus structural equality for separately allocated pointers. The universe identity ignores its tilde bit.

Pinned Go 1.27.0 and compiled Lean agreed on 8,748 exhaustive fixture rows on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/term-algebra/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/term-algebra/review`.

Evidence SHA-256: `af0a3830be32211db4d6f833f05b30314fc602852e02f56bf8344bcaebd5e492`
