# Independent review of `text/template/parse.IdentifierNode.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `93710d53363f4f08b62252d6567af1d8af32ca0c21b27c44c54cc5f13597ec3e`

Returns the raw identifier name unchanged. A nil receiver panics.

The independent native control rejected a mutant that trimmed the returned identifier bytes. It also exercised nil receivers and exact outputs in the shared fixture.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,108 profiles per declaration: 108 fixed nil, tree identity, raw bytes and integer boundaries, plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models immutable raw bytes. String storage identity, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/IdentifierNode.lean) · [Comparison](../../../../../difftest/text/template/parse/identifier-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/identifier-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=IdentifierNode.String
```
