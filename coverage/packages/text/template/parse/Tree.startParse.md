# Independent review of `text/template/parse.Tree.startParse`

**Verdict: FAITHFUL**

Evidence SHA-256: `736e549d6595a4498548053bda1500b7b63693e236bfacd35c9af5486bcb1b5f`

Pinned Go initializes the parser fields and sets lexer options from Mode and function presence. On stop it clears parser references and leaves the detached lexer and remaining fields unchanged. The Lean proofs characterize these transitions, including state retained on a nil lexer. Parser execution is outside scope.

The comparison passed 51,096 profiles per declaration, including 96 fixed profiles and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The native control distinguishes a typed-nil function binding from an absent binding and rejects mutating the detached lexer.

[Model](../../../../../lean/GoLean/Text/Template/Parse/TreeLifecycle.lean) · [Comparison](../../../../../difftest/text/template/parse/tree-lifecycle/check.go) · [Control](../../../../../difftest/text/template/parse/tree-lifecycle/review/main.go)
