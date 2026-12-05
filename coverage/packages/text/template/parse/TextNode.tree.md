# Independent review of `text/template/parse.TextNode.tree`

**Verdict: FAITHFUL**

Evidence SHA-256: `3d899022e53bd86baa22c778000825fdfc5d3f25eaabdc6e8da38da8e1bbe7f9`

Returns the exact tree pointer including nil. A nil text receiver panics.

The independent native control rejected a mutant that returned the wrong tree pointer. The shared fixture checks exact bytes and nil behavior.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,072 profiles per declaration: 72 fixed nil, Unicode, malformed byte, format and integer boundary profiles plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects tree pointer identity to a tag. Concrete addresses, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/TextNode.lean) · [Comparison](../../../../../difftest/text/template/parse/text-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/text-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=TextNode.tree
```
