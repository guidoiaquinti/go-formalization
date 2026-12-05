# Independent review of `text/template/parse.FieldNode.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `792b72a9828e891e45e7fc5634fb84effa6e95ae050f2ea58005494733a54c53`

A nil field receiver panics. Otherwise returns a fresh field with the canonical NodeField tag and unchanged position and tree pointer. The identifiers preserve all bytes and their order. The slice is nonnil and has independent backing for nonempty identifiers.

The native control rejected sharing identifier backing storage. It checked nonnil empty copies and independence in both mutation directions.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,144 profiles per declaration: 144 fixed nil, raw bytes and integer boundary profiles plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects node, tree and observable backing identity to tags. The native check compares live pointers and changes a copy identifier to check independence. Capacity, empty-slice storage identity, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/FieldNode.lean) · [Comparison](../../../../../difftest/text/template/parse/field-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/field-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=FieldNode.Copy
```
