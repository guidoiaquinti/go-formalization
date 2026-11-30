# Independent review of `go/types.termlist.intersect`

**Verdict: FAITHFUL**

The results check empty short-circuiting and ordered first identities when multiple left and right entries contribute.

Pinned Go 1.27.0 and compiled Lean agreed on 32,262 fixture rows on darwin/arm64. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/term-list/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/term-list/review`.

Evidence SHA-256: `731da46e84c713babccbdf592311c67099249c52beb02ad5e0f52c2700dda175`
