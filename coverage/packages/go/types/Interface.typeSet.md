# Independent review of `go/types.Interface.typeSet`

**Verdict: FAITHFUL**

The controls distinguish the top set for an incomplete interface and an existing cached set even when the same readiness bit is false. Native verifies identity when reusing a cache.

Pinned Go 1.27.0 and compiled Lean agreed on 952 exhaustive fixture rows on darwin/arm64 across nine declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/interface-methods/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/interface-methods/review`.

Evidence SHA-256: `5975a82dfd11640e9559a35c56f776e9d449720b2aefb0cbfc7efdc133e664c2`
