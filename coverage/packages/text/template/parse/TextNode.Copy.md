# Independent review of `text/template/parse.TextNode.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `d9a125f8a373d38cab3eeb90eaf6d7e10461cdcd11f103f73f17e665c8b31bb1`

A nil text receiver panics. Otherwise returns a fresh text node with canonical NodeText tag and unchanged position and tree pointer. The text slice is nonnil, copies all bytes, and has independent backing when nonempty.

The independent native control rejected a mutant that shared copied text storage. The shared fixture checks exact bytes and nil behavior.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,072 profiles per declaration: 72 fixed nil, Unicode, malformed byte, format and integer boundary profiles plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects node, tree and observable backing identity to tags. The native check compares live pointers and changes a copied byte. Capacity, empty-slice storage identity, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/TextNode.lean) · [Comparison](../../../../../difftest/text/template/parse/text-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/text-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=TextNode.Copy
```
