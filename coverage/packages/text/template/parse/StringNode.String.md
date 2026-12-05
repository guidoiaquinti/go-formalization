# Independent review of `text/template/parse.StringNode.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `f3f6cbde6ff0b6bce95c03541eaf1847194fe4eb2086078d1e75062fce95815b`

Returns the original Quoted field byte for byte, regardless of the decoded Text field. A nil string receiver panics.

The independent native control rejected a mutant that requoted the decoded text. The shared fixture checks exact raw bytes and nil behavior.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,048 profiles per declaration: 48 fixed nil, quoted and decoded text, malformed bytes and integer boundaries plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models raw bytes and does not parse or validate string literals. String backing identity, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/StringNode.lean) · [Comparison](../../../../../difftest/text/template/parse/string-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/string-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=StringNode.String
```
