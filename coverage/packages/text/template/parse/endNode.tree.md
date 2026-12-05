# Independent review of `text/template/parse.endNode.tree`

**Verdict: FAITHFUL**

Evidence SHA-256: `5a403cc1af9bd142b1d6743515763afa260f7d9ce0a1804ec9f591a36584c224`

Returns the exact tree pointer including nil. A nil end receiver panics.

The independent native control rejected a mutant that returned the wrong tree pointer. The shared fixture checks exact bytes and nil behavior.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,048 profiles per declaration: 48 fixed nil, delimiter, malformed bytes and integer boundaries plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects tree pointer identity to a tag. Concrete addresses, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/EndNode.lean) · [Comparison](../../../../../difftest/text/template/parse/end-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/end-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=endNode.tree
```
