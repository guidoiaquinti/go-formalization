# Independent review of `go/types.term.intersect`

**Verdict: FAITHFUL**

Controls check empty intersection, choice of the exact member against a tilde term, and right-hand universe identity when both inputs are universe sentinels.

Pinned Go 1.27.0 and compiled Lean agreed on 8,748 exhaustive fixture rows on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/term-algebra/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/term-algebra/review`.

Evidence SHA-256: `de074c2f323968f16b25c8c2ab18ab8adc60ab47e6c2a879e86f8870c3c82efb`
