# Independent review of `go/types.Checker.recordScope`

**Verdict: FAITHFUL**

Controls verify replacement of the selected map entry and retention when recording is disabled. A nil scope still fails when recording is disabled. Native fixtures preserve the unrelated entry.

Pinned Go 1.27.0 and compiled Lean agreed on 490 exhaustive fixture rows on darwin/arm64 across five declarations. Thirteen literal controls passed and rejected thirteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/checker-scopes/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-scopes/review`.

Evidence SHA-256: `45d5c0ea22fff59a7748adfa886937278dd669a64db7532f9d7d377a254ff8a6`
