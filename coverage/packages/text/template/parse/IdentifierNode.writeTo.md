# Independent review of `text/template/parse.IdentifierNode.writeTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `2ecdec4cc3013cc04999995be89f90791dfef76e156e6b963019689993ad6637`

Appends the raw name to the builder contents. A nil receiver or builder panics before any writes, even for an empty name.

The independent native control rejected a mutant that reset the existing builder prefix. It also exercised nil receivers and exact outputs in the shared fixture.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,108 profiles per declaration: 108 fixed nil, tree identity, raw bytes and integer boundaries, plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes over raw bytes. Copied builders, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/IdentifierNode.lean) · [Comparison](../../../../../difftest/text/template/parse/identifier-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/identifier-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=IdentifierNode.writeTo
```
