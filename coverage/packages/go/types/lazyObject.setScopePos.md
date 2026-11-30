# Independent review of `go/types.lazyObject.setScopePos`

**Verdict: FAITHFUL**

The stub traps for both zero and nonzero positions. Literal controls require the exact panic on a nil receiver, preservation of cached identity before resolution, and the same panic after resolution. Native replay also checks deferred resolution afterward.

Pinned Go 1.27.0 and compiled Lean agreed on 225 fixture rows on darwin/arm64. Forty-five literal controls passed and rejected forty-five altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/lazy-stubs/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/lazy-stubs/review`.

Evidence SHA-256: `78ac258052a4e1d8acc120b21bd3c9e40cd42cf8d00f69fc21bb3a348818e829`
