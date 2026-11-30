# Independent review of `cmd/compile/internal/syntax.isValue`

**Verdict: FAITHFUL**

Evidence SHA-256: `3815669a591ba3c453aa7299b891a97708cc07f25271b5660a7f50dd702f6e4e`

The predicate classifies native value forms, recurses through parentheses, and treats star without a right operand as a non-value. The right operand is tested for interface nilness. An index short-circuits before its subscript when the base qualifies. Treating every operation as a value and eagerly reading the subscript each disagreed with one of fifteen fixtures.

Pinned Go 1.27.0 on darwin/arm64 and Lean 4.35.0 agreed on 4,896 fixed and 60,000 sampled expression shapes using seeds 17, 2718 and 65537. The model covers finite acyclic shapes, expression identity, representative typed-nil nodes and panic occurrence.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/expr-shape/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/expr-shape/review/main.go
```
