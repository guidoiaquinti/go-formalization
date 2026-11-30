# Independent review of `go/types.ndigits`

**Verdict: FAITHFUL**

The controls distinguish 9 from 10, 99 from 100, and use the platform minimum signed integer to verify the signed first branch.

Pinned Go 1.27.0 and compiled Lean agreed on 1,747 fixture rows on darwin/arm64. Fifteen literal controls passed and rejected fifteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/writer-bytes/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/writer-bytes/review`.

Evidence SHA-256: `fad792534db3d3dfa5719b1316e9ea8be44c1ded05dd635e0d19a2de85e7801c`
