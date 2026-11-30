# Independent review of `go/types.Scope.WriteTo`

**Verdict: FAITHFUL**

Literal normalized text checks sorted members, multiple children in insertion order, nested indentation and non-ASCII comment bytes. Negative indentation yields the pinned panic before writing any bytes to the builder.

Pinned Go 1.27.0 and compiled Lean agreed on 2,560 exhaustive fixture rows on darwin/arm64 across three declarations. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/scope-display/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/scope-display/review`.

Evidence SHA-256: `19d9679bfd559f5ace5883fc714a7bfd753c07a040ba5f13f068981b1adcc8de`
