# Independent review of `text/template/parse.FieldNode.writeTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `d4649336b17244de625c7d14b2c7df9d30b719c579182efbe42f117ee508eb4c`

Appends each identifier with a leading period to the builder contents in slice order. A nil receiver panics before any writes. A nil builder panics only for a nonempty identifier slice.

The native control rejected clearing an existing builder prefix. It distinguished no identifiers from a single empty identifier when the builder is nil.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,144 profiles per declaration: 144 fixed nil, raw bytes and integer boundary profiles plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes over raw bytes. Copied builders, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/FieldNode.lean) · [Comparison](../../../../../difftest/text/template/parse/field-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/field-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=FieldNode.writeTo
```
