# Independent review of `text/template/parse.StringNode.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `bc304646612290f735b9b10ce00ea239ab00f7cb38d8a9463e80b53da4bb5e74`

A nil string receiver panics. Otherwise returns a fresh string node with canonical NodeString tag and unchanged position, tree pointer, original quoted representation and decoded text.

The independent native control rejected a mutant that swapped the quoted and decoded text fields. The shared fixture checks exact raw bytes and nil behavior.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,048 profiles per declaration: 48 fixed nil, quoted and decoded text, malformed bytes and integer boundaries plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects node and tree identity to tags. The native check compares live pointers and changes both fields on the copy. String backing identity, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/StringNode.lean) · [Comparison](../../../../../difftest/text/template/parse/string-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/string-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=StringNode.Copy
```
