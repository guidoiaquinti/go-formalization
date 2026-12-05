# Independent review of `text/template/parse.Tree.hasFunction`

**Verdict: FAITHFUL**

Evidence SHA-256: `eec3c07b192a8d07286bcac5938a14b1e34c83b5cd6b51bd7030f2091a30b253`

Pinned Go tests exact name keys for nonnil interface values and treats typed nil function values as nonnil bindings. The constructor uses the canonical tag and assigns the supplied metadata and pointer fields directly. The Lean proofs characterize both operations with projected map entries and pointer identities, and the native test checks the actual identities.

The comparison passed 51,072 profiles per declaration, including 72 fixed profiles and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The reviewer control rejects presence-only lookup and copying the supplied pipeline. Allocation failure, concurrent map changes and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/TreeFunctionsTemplate.lean) · [Comparison](../../../../../difftest/text/template/parse/tree-functions-template/check.go) · [Control](../../../../../difftest/text/template/parse/tree-functions-template/review/main.go)
