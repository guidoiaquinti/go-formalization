# Independent review of `go/types.Interface.Methods`

**Verdict: FAITHFUL**

Fixed early and full iteration controls verify exact method identities and order, including the inherited method. The native check also verifies that constructing the iterator leaves the cache unchanged until it is run.

Pinned Go 1.27.0 and compiled Lean agreed on 952 exhaustive fixture rows on darwin/arm64 across nine declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/interface-methods/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/interface-methods/review`.

Evidence SHA-256: `0b8f7ca763f7af1951b35b4d8fc7983690206867d6dde236778be0b34f2fb57d`
