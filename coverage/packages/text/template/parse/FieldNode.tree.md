# Independent review of `text/template/parse.FieldNode.tree`

**Verdict: FAITHFUL**

Evidence SHA-256: `e5e1ab00721e05d87458162869a7ec41670d78345d1fda973052be091bce5539`

Returns the exact tree pointer including nil. A nil field receiver panics.

The native control rejected replacing the stored tree with a newly allocated pointer.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,144 profiles per declaration: 144 fixed nil, raw bytes and integer boundary profiles plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects tree pointer identity to a tag. Concrete addresses, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/FieldNode.lean) · [Comparison](../../../../../difftest/text/template/parse/field-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/field-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=FieldNode.tree
```
