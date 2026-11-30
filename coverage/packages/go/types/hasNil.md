# Independent review of `go/types.hasNil`

**Verdict: FAITHFUL**

Literal controls cover a mixed constraint containing a disallowed type, nil pair constraints, an entirely nilable constraint, unsafe pointer, untyped nil, and an array of slices. The model classifies resolved kinds and excludes synthetic nested parameter terms.

Pinned Go 1.27.0 and compiled Lean agreed on 600 fixture rows on darwin/arm64. Eleven literal controls passed and rejected eleven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/underlying-sequence/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/underlying-sequence/review`.

Evidence SHA-256: `ab74c004e9ef950b4eaccaccea86b52a2c2348ba2b376464421655806e65d2a3`
