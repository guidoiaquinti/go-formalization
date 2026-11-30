# Independent review of `go/types.Checker.interfacePtrError`

**Verdict: FAITHFUL**

The native receipts distinguish exact quoted checker-local formatting, aliased type-parameter bases, a named pointer’s printed name, and the invalid pointer-base panic.

Pinned Go 1.27.0 and compiled Lean agreed on 2,677 exhaustive fixture rows on darwin/arm64 across four declarations. Thirteen literal controls passed and rejected thirteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/package-format/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/package-format/review`.

Evidence SHA-256: `b642ce962a9889c91cd77239e7eb7e64ae84b67810e2de5f93347e805c028e83`
