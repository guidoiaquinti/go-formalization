# Independent review of `go/types.maxType`

**Verdict: FAITHFUL**

Literal controls distinguish same object identity from structurally equal pointers, both orientations of ties between distinct untyped basic objects, numeric precedence, same typed nil identity, and the separate numeric classification flags including the synthetic negative kind.

Pinned Go 1.27.0 and compiled Lean agreed on 1,369 fixture rows on darwin/arm64. Fifteen literal controls passed and rejected fifteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/default-numeric/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/default-numeric/review`.

Evidence SHA-256: `d641babeed7af7c65a340e0e55486c11bfcffbb87b293a785ee2245bdb71e2af`
