# Independent review of `text/template/parse.ActionNode.tree`

**Verdict: FAITHFUL**

Evidence SHA-256: `d570187421a28fdd8edde3c871df2a15ae609f90f5420e50f845d3204cb1386b`

Returns the exact receiver tree pointer including nil. A nil action panics.

The native control rejected returning a cached pointer instead of the receiver tree. It covered changing tree identity and nil receiver panic.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,128 profiles per declaration: 128 fixed nil, delimiter, delegated failure and integer boundary cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects tree pointer identity to a tag. Concrete addresses, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ActionNode.lean) · [Comparison](../../../../../difftest/text/template/parse/action-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/action-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ActionNode.tree
```
