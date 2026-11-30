# Independent review of `go/types._TypeSet.String`

**Verdict: FAITHFUL**

Literal controls check the empty-set short circuit even with comparable and methods present, universal terms with and without metadata, the preserved method order, and the spacing and delimiters for a concrete union.

Pinned Go 1.27.0 and compiled Lean agreed on 42,632 fixture rows on darwin/arm64. Nine literal controls passed and rejected nine altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/typeset-metadata/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/typeset-metadata/review`.

Evidence SHA-256: `be71c48861a596b1f98a40ded7b53e0c7e40a9e25059ef45374bc2628f0ba9f7`
