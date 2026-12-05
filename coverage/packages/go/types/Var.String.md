# Independent review of `go/types.Var.String`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source chooses the field or variable prefix from the descriptor classification. Exact package-scope occupancy and a nonempty path determine qualification, independently of whether a type suffix is present. The general formatting theorem checks the complete result independently of the shared qualifier and covers both prefixes and every projected scope and type combination. General type rendering and exact nil-receiver panic payload remain outside scope. [Model](../../../../lean/GoLean/Go/Types/VarString.lean) · [Comparison](../../../../difftest/go/types/var-string/check.go)

All 1,873 pinned Go and interpreted Lean cases and six independent controls passed. Ignoring scope occupancy, adding a dot for an empty path, replacing the field prefix with the variable prefix, and appending a space without a type each failed the registered Var proof. With proofs omitted for negative control, those mutations failed reviewer rows 3, 2, 2 and 2, respectively. [Reviewer control](../../../../difftest/go/types/var-string/review/main.go)

Evidence SHA-256: `9ff7c354bf705618db183dd3ceeef60a94c61613c6ccd1a421a493bd7a5982c4`
