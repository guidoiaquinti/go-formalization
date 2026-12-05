# Independent review of `text/template/parse.StringNode.writeTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `6612a6cea5c1ff6743bae74e1c60545ea82e324a75f87f34432fde65dd1d4672`

Appends the original Quoted field byte for byte to existing builder contents. A nil receiver or builder panics before any writes.

The independent native control rejected a mutant that wrote decoded instead of quoted bytes. The shared fixture checks exact raw bytes and nil behavior.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,048 profiles per declaration: 48 fixed nil, quoted and decoded text, malformed bytes and integer boundaries plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes over raw bytes. Copied builders, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/StringNode.lean) · [Comparison](../../../../../difftest/text/template/parse/string-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/string-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=StringNode.writeTo
```
