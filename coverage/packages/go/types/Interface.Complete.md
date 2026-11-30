# Independent review of `go/types.Interface.Complete`

**Verdict: FAITHFUL**

The control verifies the original pointer, complete bit, and cache computed from method and term restrictions, while retaining the optional metadata.

Pinned Go 1.27.0 and compiled Lean agreed on 952 exhaustive fixture rows on darwin/arm64 across nine declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/interface-methods/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/interface-methods/review`.

Evidence SHA-256: `6f9f8f70f6b4eed821c42a44ad401eab7f0451532c81d47b8c5616c7412fcc4a`
