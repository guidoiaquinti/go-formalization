# Independent review of `go/types.subster.term`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 implementation delegates substitution of the stored type, then returns the original term when the type descriptor compares equal and allocates a new term preserving the tilde flag when it differs. A nil term causes a dereference panic before delegation. A nil stored type reaches the separate `nil typ` panic in `subst.typ`. The four kernel-checked equations cover both pointer-identity outcomes and both panics for arbitrary represented identities and tilde flags. The model takes the delegated result as input. Recursive substitution internals remain outside this claim. [Lean model](../../../../lean/GoLean/Go/Types/SubsterTerm.lean)

The pinned in-package comparison and interpreted Lean driver agreed on all 40 rows. The independent control passed six cases covering both tilde flags on preserved and freshly allocated terms, a one-step substitution through a two-edge map, and both nil panics. Mutations that always allocated for unchanged descriptors, dropped the tilde flag on rebuild, or merged the two panic outcomes each failed their corresponding theorem. With proofs omitted for negative control, the same mutations were rejected by independent comparison rows 1, 4 and 6 respectively. [Comparison](../../../../difftest/go/types/subster-term/check.go) · [Reviewer control](../../../../difftest/go/types/subster-term/review/main.go) · [Native fixture](../../../../difftest/go/types/subster-term/review/testdata/subster_term_review_test.go)

Evidence SHA-256: `c17dd418053851b01d06a5eb1e8f95d019e03d2e668b47e99376e39482a8796b`
