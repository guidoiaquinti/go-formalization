# Independent review of `go/types.Scope.lookupIgnoringCase`

**Verdict: FAITHFUL**

The controls check Kelvin-sign folding in ascending name order, the export-only exclusion of lowercase k, Greek folding and an empty query. Native verifies exact object identity and lazy resolution counts for every name.

Pinned Go 1.27.0 and compiled Lean agreed on 2,560 exhaustive fixture rows on darwin/arm64 across three declarations. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/scope-display/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/scope-display/review`.

Evidence SHA-256: `e96e4df2930179cdaed33091d2c3323d9d2d412fc2c56b7075e0ebeecea021a8`
