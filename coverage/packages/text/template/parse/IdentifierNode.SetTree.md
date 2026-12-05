# Independent review of `text/template/parse.IdentifierNode.SetTree`

**Verdict: FAITHFUL**

Evidence SHA-256: `a0990adb53acc2425a8c4492a0d63ac97beba4b0dfae439d0deec9115d48ef71`

Sets the receiver tree pointer to the supplied value, including nil, and returns the same receiver. Leaves position, tag and name unchanged. A nil receiver panics.

The independent native control rejected a mutant that ignored a nil tree. It also exercised nil receivers and exact outputs in the shared fixture.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,108 profiles per declaration: 108 fixed nil, tree identity, raw bytes and integer boundaries, plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects node and tree pointer identity to tags. Concurrent mutation and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/IdentifierNode.lean) · [Comparison](../../../../../difftest/text/template/parse/identifier-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/identifier-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=IdentifierNode.SetTree
```
