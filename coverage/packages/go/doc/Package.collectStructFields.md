# Independent review of `go/doc.Package.collectStructFields`

**Verdict: FAITHFUL**

Evidence SHA-256: `9c4e508ff18197b4882bacd271a1a3520c93ac1a7f3f14832438295da2e73c13`

Pinned Go classifies each type spec before collecting its named members. The registered Lean theorems characterize qualified byte keys and partial writes when a malformed selected field interrupts collection. The model projects the AST and delegates symbol insertion to the existing collectValues model.

The comparison passed 60,012 profiles per declaration on Go 1.27.0, Darwin arm64, including 12 fixed profiles and 20,000 per PCG seed pair (17,0), (2718,0), and (65537,0). The reviewer control distinguishes the collectors on a mixed declaration with an unnamed embedded field and a raw-byte type name. It rejects substituting the opposite collector. Allocation failures and panic payloads are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/CollectTypeMembers.lean) · [Comparison](../../../../difftest/go/doc/collect-type-members/check.go) · [Control](../../../../difftest/go/doc/collect-type-members/review/main.go)
