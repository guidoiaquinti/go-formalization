# Independent review of `go/types.Default`

**Verdict: FAITHFUL**

Literal controls check universe rune identity, preserved typed nil, ordinary nil, named and aliased values, and the kind-driven conversion of a synthetic untyped rune with missing classification flags.

Pinned Go 1.27.0 and compiled Lean agreed on 1,369 fixture rows on darwin/arm64. Fifteen literal controls passed and rejected fifteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/default-numeric/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/default-numeric/review`.

Evidence SHA-256: `9fe84bd7591ffe84fe8f85b4a966220c6cfd643dff3173871ff8dbc1d4450946`
