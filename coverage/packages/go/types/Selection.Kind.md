# Independent review of `go/types.Selection.Kind`

**Verdict: FAITHFUL**

Evidence SHA-256: `97af72929a338b21412a831f953e4af7130ccbb53ad07818d138acc699309d61`

The field accessor returns the exact stored SelectionKind even for the out-of-enum negative value. The fixed control rejects defaulting to FieldVal. The nil receiver was checked for the pinned panic category.

The pinned darwin/arm64 Go 1.27.0 and Lean replay matched all 451 cases in the finite constructed metadata pool, plus four fixed controls. The controls rejected seven altered observations and a separate Go backing test rejected copying.
