# Independent review of `go/types.safeUnderlying`

**Verdict: FAITHFUL**

The direct pending Named and a separate alias of an unresolved Named return the nil cached field without making it ready. The same native fixtures then use the ordinary underlying path and verify that it resolves the object and marks it ready.

Pinned Go 1.27.0 and compiled Lean agreed on 28 exhaustive fixture rows on darwin/arm64 across three declarations. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/interface-projection/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/interface-projection/review`.

Evidence SHA-256: `ede25238d9a6ba2cf09b6b255cc39cf513e758d3a75f76d239b01af92c291f6c`
