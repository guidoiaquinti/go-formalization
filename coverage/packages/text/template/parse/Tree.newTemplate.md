# Independent review of `text/template/parse.Tree.newTemplate`

**Verdict: FAITHFUL**

Evidence SHA-256: `90131ee107263f7d294df48517cfc05b762596a640a6f37bcf69dd6b05b74f42`

Pinned Go tests exact name keys for nonnil interface values and treats typed nil function values as nonnil bindings. The constructor uses the canonical tag and assigns the supplied metadata and pointer fields directly. The Lean proofs characterize both operations with projected map entries and pointer identities, and the native test checks the actual identities.

The comparison passed 51,072 profiles per declaration, including 72 fixed profiles and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The reviewer control rejects presence-only lookup and copying the supplied pipeline. Allocation failure, concurrent map changes and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/TreeFunctionsTemplate.lean) · [Comparison](../../../../../difftest/text/template/parse/tree-functions-template/check.go) · [Control](../../../../../difftest/text/template/parse/tree-functions-template/review/main.go)
