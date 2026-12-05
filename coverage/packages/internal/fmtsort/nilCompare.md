# Independent review of `internal/fmtsort.nilCompare`

**Verdict: FAITHFUL**

Evidence SHA-256: `6847441b069bbbf75391d02f5e91b77435c4877e7c9ef414e93b20d0a8327846`

The Lean theorem covers all four nil flag pairs. Pinned Go returns zero and false for two nonnil values and otherwise handles the pair with nil ordered before nonnil. The native comparison exhausts 24 combinations across six supported reflect kinds. The reviewer control distinguishes a nil interface from a nonnil interface that contains a typed nil pointer and rejects reversed ordering. Invalid values and unsupported kinds are outside scope.

[Model](../../../../lean/GoLean/Internal/FmtSort/Compare.lean) · [Comparison](../../../../difftest/internal/fmtsort/compare/check.go) · [Control](../../../../difftest/internal/fmtsort/compare/review/main.go)
