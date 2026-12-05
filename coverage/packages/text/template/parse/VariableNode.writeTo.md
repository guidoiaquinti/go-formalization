# Independent review of `text/template/parse.VariableNode.writeTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `2079f24862804a54ef9284d5ca046944c25b84d10605046a99548bfed29ba889`

Appends raw identifiers joined by periods to the builder contents in slice order, with no period before the first identifier. A nil receiver panics before any writes. A nil builder panics only for a nonempty identifier slice.

The native control rejected dropping an empty identifier and checked the nil-builder boundary for zero versus one empty identifier.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,144 profiles per declaration: 144 fixed nil, raw bytes and integer boundary profiles plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes over raw bytes. Copied builders, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/VariableNode.lean) · [Comparison](../../../../../difftest/text/template/parse/variable-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/variable-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=VariableNode.writeTo
```
