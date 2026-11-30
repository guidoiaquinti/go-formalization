# Independent review of `go/types.termlist.includes`

**Verdict: FAITHFUL**

Controls distinguish a named type accepted by a tilde term from that type rejected by a list of ordinary terms.

Pinned Go 1.27.0 and compiled Lean agreed on 32,262 fixture rows on darwin/arm64. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/term-list/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/term-list/review`.

Evidence SHA-256: `991748341d9aa5aad6328d7322b144ae4453f051ed650eb8eb9166c93d144d07`
