# Independent review of `go/types.subster.typOrNil`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 wrapper tests the Type interface directly. Nil returns the canonical `Typ[Invalid]` descriptor. A typed nil inhabits a nonnil interface and reaches `subst.typ`, which can return a typed nil or panic depending on its dynamic type. The kernel-checked equations quantify over the delegated callback and independently constrain canonical invalid, successful identity propagation and fault propagation. Recursive substitution and exact platform panic payloads are outside the claim. [Lean model](../../../../lean/GoLean/Go/Types/SubsterTypOrNil.lean)

The pinned in-package comparison and interpreted Lean driver agreed on all 22 rows. Four independent controls passed for nil interface, a mapped parameter returning a typed nil, preservation of a typed nil basic descriptor and a typed nil pointer panic. Go uses real interface descriptors in these controls. Mutations that called the delegate on nil, bypassed it for one descriptor identity, or swallowed its fault failed the proof set. With the proofs omitted for negative control, those mutations failed reviewer rows 1, 2 and 4 respectively. [Comparison](../../../../difftest/go/types/subster-typ-or-nil/check.go) · [Reviewer control](../../../../difftest/go/types/subster-typ-or-nil/review/main.go) · [Native fixture](../../../../difftest/go/types/subster-typ-or-nil/review/testdata/subster_typ_or_nil_review_test.go)

Evidence SHA-256: `c2d39fd48ab1656ed7200b89cc2b97ecf7bfa36c2155205e34554a72f7b9cf44`
