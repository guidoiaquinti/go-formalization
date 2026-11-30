# Independent review of `go/types.lazyObject.setOrder`

**Verdict: FAITHFUL**

The stub traps for zero, one and the maximum uint32 value. Literal controls require the exact panic on a nil receiver, preservation of cached identity before resolution, and the same panic after resolution. Native replay also checks deferred resolution afterward.

Pinned Go 1.27.0 and compiled Lean agreed on 225 fixture rows on darwin/arm64. Forty-five literal controls passed and rejected forty-five altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/lazy-stubs/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/lazy-stubs/review`.

Evidence SHA-256: `3eaca24f00b2cec27049c717831baaaa243f73d95889aa32d4f171a9f9aff6e1`
