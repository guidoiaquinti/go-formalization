# Independent review of `go/types.lazyObject.order`

**Verdict: FAITHFUL**

The stub traps before it can read a stored object order. Literal controls require the exact panic on a nil receiver, preservation of cached identity before resolution, and the same panic after resolution. Native replay also checks deferred resolution afterward.

Pinned Go 1.27.0 and compiled Lean agreed on 225 fixture rows on darwin/arm64. Forty-five literal controls passed and rejected forty-five altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/lazy-stubs/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/lazy-stubs/review`.

Evidence SHA-256: `a351f6fa6c38702d8ffb3d698aa595d7f79404012137546aa3d8dd459b016e1b`
