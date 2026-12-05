# Independent review of `text/template/parse.VariableNode.tree`

**Verdict: FAITHFUL**

Evidence SHA-256: `0199f4ef828067399f39c9ad2c3ad2bd68745acec8ee460703eae33ecdf51909`

Returns the exact tree pointer including nil. A nil variable receiver panics.

The native control rejected reusing a pointer for structurally equal but distinct trees.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,144 profiles per declaration: 144 fixed nil, raw bytes and integer boundary profiles plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects tree pointer identity to a tag. Concrete addresses, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/VariableNode.lean) · [Comparison](../../../../../difftest/text/template/parse/variable-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/variable-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=VariableNode.tree
```
