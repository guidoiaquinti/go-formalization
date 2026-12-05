# Independent review of `text/template/parse.endNode.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `fc9fca544f35ef5f6102524fcd5c7979b4f3ec4813c1fb8c2623c3dbae1c27d1`

Returns the tree’s raw left delimiter, the literal end keyword and the raw right delimiter in that order. A nil receiver or tree panics.

The independent native control rejected a mutant that hard-coded delimiters. The shared fixture checks exact bytes and nil behavior.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,048 profiles per declaration: 48 fixed nil, delimiter, malformed bytes and integer boundaries plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models raw bytes and does not parse or validate template delimiters. Allocation failure, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/EndNode.lean) · [Comparison](../../../../../difftest/text/template/parse/end-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/end-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=endNode.String
```
