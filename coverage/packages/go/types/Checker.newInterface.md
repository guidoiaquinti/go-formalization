# Independent review of `go/types.Checker.newInterface`

**Verdict: FAITHFUL**

The controls distinguish nil checker from an empty cleanup schedule on a real checker and preserve existing cleanup order before appending the new pointer. A second native call with that same checker checks distinct allocation and ordered append.

Pinned Go 1.27.0 and compiled Lean agreed on 48 exhaustive fixture rows on darwin/arm64 across two declarations. Nine literal controls passed and rejected nine altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/interface-layout/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/interface-layout/review`.

Evidence SHA-256: `e0fbba94985c4d5379957d6841d590b7ff161642471c0278573bdeb8ddcd3c3b`
