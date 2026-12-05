# Independent review of `text/template/parse.StringNode.tree`

**Verdict: FAITHFUL**

Evidence SHA-256: `c5a473446a27ff3f49bc6c4c80838c54e224fcbb4629fc08aeb835eddc5378ee`

Returns the exact tree pointer including nil. A nil string receiver panics.

The independent native control rejected a mutant that returned the wrong tree pointer. The shared fixture checks exact raw bytes and nil behavior.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,048 profiles per declaration: 48 fixed nil, quoted and decoded text, malformed bytes and integer boundaries plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects tree pointer identity to a tag. Concrete addresses, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/StringNode.lean) · [Comparison](../../../../../difftest/text/template/parse/string-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/string-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=StringNode.tree
```
