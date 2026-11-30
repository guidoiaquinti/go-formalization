# Independent review of `go/types.Checker.openScope`

**Verdict: FAITHFUL**

Controls verify the exact AST extent and comment, ordinal three after two previous children, and a new child of Universe whose attachment and ordinal stay zero. A nil AST interface triggers failure before attachment, recording or current-scope replacement.

Pinned Go 1.27.0 and compiled Lean agreed on 490 exhaustive fixture rows on darwin/arm64 across five declarations. Thirteen literal controls passed and rejected thirteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/checker-scopes/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-scopes/review`.

Evidence SHA-256: `cd4a985989410e6fca8a84e3a47214cec0e88165074979839f615a862665da08`
