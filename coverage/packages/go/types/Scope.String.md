# Independent review of `go/types.Scope.String`

**Verdict: FAITHFUL**

The literal expectations keep the root header, sorted fields and final newline at depth zero even when the corresponding explicit WriteTo fixture traverses children or uses nonzero indentation.

Pinned Go 1.27.0 and compiled Lean agreed on 2,560 exhaustive fixture rows on darwin/arm64 across three declarations. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/scope-display/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/scope-display/review`.

Evidence SHA-256: `464b4cdc8a4f0d2ead7aadca13c2969096937051127fe1bc677eb63e6e7c7d43`
