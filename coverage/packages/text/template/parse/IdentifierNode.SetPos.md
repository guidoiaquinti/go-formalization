# Independent review of `text/template/parse.IdentifierNode.SetPos`

**Verdict: FAITHFUL**

Evidence SHA-256: `1c3e5ecf1f20551d7dc216267eb9a98d0107afa20adb52fa80ce7b06c29e249d`

Sets the receiver position to the supplied value and returns the same receiver, preserving the tag, name and tree. A nil receiver panics.

The independent native control rejected a mutant that copied the receiver instead of mutating it. It also exercised nil receivers and exact outputs in the shared fixture.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,108 profiles per declaration: 108 fixed nil, tree identity, raw bytes and integer boundaries, plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects node and tree pointer identity to tags and models positions as signed native integer values without arithmetic. Concurrent mutation and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/IdentifierNode.lean) · [Comparison](../../../../../difftest/text/template/parse/identifier-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/identifier-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=IdentifierNode.SetPos
```
