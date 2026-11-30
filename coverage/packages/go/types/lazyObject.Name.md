# Independent review of `go/types.lazyObject.Name`

**Verdict: FAITHFUL**

The cached and resolved objects do not supply a name through this stub. Literal controls require the exact panic on a nil receiver, preservation of cached identity before resolution, and the same panic after resolution. Native replay also checks deferred resolution afterward.

Pinned Go 1.27.0 and compiled Lean agreed on 225 fixture rows on darwin/arm64. Forty-five literal controls passed and rejected forty-five altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/lazy-stubs/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/lazy-stubs/review`.

Evidence SHA-256: `ff7f1cc6e87c64a5ca58932eb39aefe0fdf2f2abd87811260fb71a33948d05d3`
