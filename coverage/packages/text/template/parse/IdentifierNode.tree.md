# Independent review of `text/template/parse.IdentifierNode.tree`

**Verdict: FAITHFUL**

Evidence SHA-256: `c04afa5d2300e47b835a4db579f1259d1ccd82fef0a3bd14499d180536444f89`

Returns the receiver tree pointer including nil. A nil receiver panics.

The independent native control rejected a mutant that returned the wrong structurally equal tree. It also exercised nil receivers and exact outputs in the shared fixture.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,108 profiles per declaration: 108 fixed nil, tree identity, raw bytes and integer boundaries, plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects tree pointer identity to a tag. Concrete addresses, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/IdentifierNode.lean) · [Comparison](../../../../../difftest/text/template/parse/identifier-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/identifier-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=IdentifierNode.tree
```
