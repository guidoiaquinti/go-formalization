# Independent review of `go/types.lazyObject.Pkg`

**Verdict: FAITHFUL**

The cached and resolved objects do not expose a package through this stub. Literal controls require the exact panic on a nil receiver, preservation of cached identity before resolution, and the same panic after resolution. Native replay also checks deferred resolution afterward.

Pinned Go 1.27.0 and compiled Lean agreed on 225 fixture rows on darwin/arm64. Forty-five literal controls passed and rejected forty-five altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/lazy-stubs/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/lazy-stubs/review`.

Evidence SHA-256: `d0ea1516cc8c66ff439f183cbd1d7671a659620d644f1f420e358fdb03e07bef`
