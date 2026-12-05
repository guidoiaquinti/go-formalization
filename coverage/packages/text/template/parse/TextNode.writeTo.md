# Independent review of `text/template/parse.TextNode.writeTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `13db56dd9b1482ea569d27e07fe03255df992b126fd3ee5fc26b51122adca57f`

Appends the formatted text to the builder contents under package default %s and the internal test override %q. A nil receiver or builder panics before any writes.

The independent native control rejected a mutant that reset the existing builder prefix. The shared fixture checks exact bytes and nil behavior.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,072 profiles per declaration: 72 fixed nil, Unicode, malformed byte, format and integer boundary profiles plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes and the two pinned formats, delegating quoted output to the existing strconv.quote model. Other format mutations, copied builders, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/TextNode.lean) · [Comparison](../../../../../difftest/text/template/parse/text-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/text-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=TextNode.writeTo
```
