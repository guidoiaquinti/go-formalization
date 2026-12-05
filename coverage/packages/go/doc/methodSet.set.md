# Independent review of `go/doc.methodSet.set`

**Verdict: FAITHFUL**

Evidence SHA-256: `359b454d76297391d2392ed37cf699205cfacc5982734d6d8d7b45ea86b0e8ea`

Retains a documented entry before inspecting the replacement receiver or doc. Otherwise installs a fresh function under the exact byte name with the incoming declaration identity, projected documentation text, equal Recv and Orig, and zero promotion level. Only a successful installation can consume the AST doc, and PreserveAST prevents consumption. Nil-map assignments and failed dereferences leave the method map and AST unchanged.

The independent native control checked documented collisions, exact receiver fields, AST preservation and doc consumption. A pinned-Go source mutation keeping an existing undocumented entry failed the replacement assertion.

Same-package pinned Go 1.27.0 darwin/arm64 versus independent branch expectations and compiled Lean. Twelve fixed and 60,000 randomized cases at PCG seeds 17, 2718 and 65537, stream 0. Covers nil map or declaration, nil name, stored nil, documented and undocumented collisions, explicit and malformed receivers, nil and malformed doc, arbitrary byte names, and preservation.

Models a finite projected receiver list and reuses recvString for receiver formatting. CommentGroup.Text and its failure are projected. Body and unrelated AST fields are untouched by the source. Allocation failure, stack exhaustion, and panic payload are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/MethodSetSet.lean) · [Comparison](../../../../difftest/go/doc/method-set-set/check.go) · [Reviewer control](../../../../difftest/go/doc/method-set-set/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=methodSet.set
```
