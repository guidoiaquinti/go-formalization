# Independent review of `go/types.Interface.cleanup`

**Verdict: FAITHFUL**

Complete and incomplete controls distinguish when cleanup fills the cache. Both verify that cleanup clears the checker and embedding positions.

Pinned Go 1.27.0 and compiled Lean agreed on 952 exhaustive fixture rows on darwin/arm64 across nine declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/interface-methods/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/interface-methods/review`.

Evidence SHA-256: `df7f60aae7fff8b5cbb7eed8467788e5624d80bde3a186bb5d9499dccb18a8b1`
