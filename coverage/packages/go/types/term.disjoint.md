# Independent review of `go/types.term.disjoint`

**Verdict: FAITHFUL**

The controls test distinct pointer targets and overlap found only after applying the opposite tilde to a named type. Two unusual tilde terms also exercise both underlying projections.

Pinned Go 1.27.0 and compiled Lean agreed on 8,748 exhaustive fixture rows on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/term-algebra/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/term-algebra/review`.

Evidence SHA-256: `dfee23ac86be28ba3281f93f816cd924a99b7038628a388de301d860dc6f9649`
