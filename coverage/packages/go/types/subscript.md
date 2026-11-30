# Independent review of `go/types.subscript`

**Verdict: FAITHFUL**

The controls check the single zero digit, decimal order with interior zeros, and the complete twenty-digit encoding of the maximum unsigned 64-bit value.

Pinned Go 1.27.0 and compiled Lean agreed on 5,434 boundary rows and 30,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/annotation-text/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/annotation-text/review`.

Evidence SHA-256: `a37bbfefaf96bd53150baa66c56e8ba51f8158c4480ff1bef35ea95388627953`
