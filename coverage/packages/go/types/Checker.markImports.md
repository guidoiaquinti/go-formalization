# Independent review of `go/types.Checker.markImports`

**Verdict: FAITHFUL**

Literal controls distinguish pointer identity from duplicate path text and follow a graph cycle. A second native traversal after changing an already visited package’s imports checks that the seen identity is skipped.

Pinned Go 1.27.0 and compiled Lean agreed on 2,677 exhaustive fixture rows on darwin/arm64 across four declarations. Thirteen literal controls passed and rejected thirteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/package-format/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/package-format/review`.

Evidence SHA-256: `4bedd3db30f4f397d5c5492277d0068e97ef16ec6c47563e5e093d79fd2c8f0f`
