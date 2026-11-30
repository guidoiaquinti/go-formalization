# Independent review of `go/types.lazyObject.scopePos`

**Verdict: FAITHFUL**

The stub traps before it can return a scope position. Literal controls require the exact panic on a nil receiver, preservation of cached identity before resolution, and the same panic after resolution. Native replay also checks deferred resolution afterward.

Pinned Go 1.27.0 and compiled Lean agreed on 225 fixture rows on darwin/arm64. Forty-five literal controls passed and rejected forty-five altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/lazy-stubs/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/lazy-stubs/review`.

Evidence SHA-256: `451334e0468ace3a8216d95dadf83b30c2fff2ffd5544a8ee4a4a40977b0107a`
