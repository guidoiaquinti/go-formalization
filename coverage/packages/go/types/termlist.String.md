# Independent review of `go/types.termlist.String`

**Verdict: FAITHFUL**

The literal controls distinguish empty storage from two stored nil terms and retain duplicate spellings and their original order.

Pinned Go 1.27.0 and compiled Lean agreed on 32,262 fixture rows on darwin/arm64. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/term-list/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/term-list/review`.

Evidence SHA-256: `b8d573d3d860826c6f85137b8ee59ecaa248427aaaadb420d107eaba8a25eeac`
