# Independent review of `text/template/parse.Tree.stopParse`

**Verdict: FAITHFUL**

Evidence SHA-256: `542a331a3d76041a86eec74e83cc38871bc7a0a2ab3bfb188b51ea2f6faa46ae`

Pinned Go initializes the parser fields and sets lexer options from Mode and function presence. On stop it clears parser references and leaves the detached lexer and remaining fields unchanged. The Lean proofs characterize these transitions, including state retained on a nil lexer. Parser execution is outside scope.

The comparison passed 51,096 profiles per declaration, including 96 fixed profiles and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The native control distinguishes a typed-nil function binding from an absent binding and rejects mutating the detached lexer.

[Model](../../../../../lean/GoLean/Text/Template/Parse/TreeLifecycle.lean) · [Comparison](../../../../../difftest/text/template/parse/tree-lifecycle/check.go) · [Control](../../../../../difftest/text/template/parse/tree-lifecycle/review/main.go)
