# Independent review of `text/template/parse.VariableNode.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `2c8983984c55ff680b2299923a46cd20ad6496e7998af208178d8d2c14c45b28`

A nil variable receiver panics. Otherwise returns a fresh variable with the canonical NodeVariable tag and unchanged position and tree pointer. The identifiers preserve all bytes and their order. The slice is nonnil and has independent backing for nonempty identifiers.

The native control rejected a nil identifier slice returned from Copy. It also checked nonempty backing independence in both mutation directions.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,144 profiles per declaration: 144 fixed nil, raw bytes and integer boundary profiles plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects node, tree and observable backing identity to tags. The native check compares live pointers and changes a copy identifier to check independence. Capacity, empty-slice storage identity, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/VariableNode.lean) · [Comparison](../../../../../difftest/text/template/parse/variable-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/variable-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=VariableNode.Copy
```
