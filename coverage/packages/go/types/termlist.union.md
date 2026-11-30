# Independent review of `go/types.termlist.union`

**Verdict: FAITHFUL**

Controls verify exact concatenation effects with adequate or inadequate spare capacity. They also verify first-term identity after normalization.

Pinned Go 1.27.0 and compiled Lean agreed on 32,262 fixture rows on darwin/arm64. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/term-list/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/term-list/review`.

Evidence SHA-256: `3c202c2e137438100bd44f111c9fd1fb929ce06f0a88b50046b3a899d29fc153`
