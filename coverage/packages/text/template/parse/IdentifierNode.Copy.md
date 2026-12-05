# Independent review of `text/template/parse.IdentifierNode.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `1c6c9db5e1a86b3533fe59f483adcf130cf57bdafd3cf85354b52b34be1b736a`

A nil identifier receiver panics. Otherwise returns a fresh identifier with the canonical NodeIdentifier tag and unchanged position, tree pointer (including nil), and raw name.

The independent native control rejected a mutant that retained a noncanonical input tag. It also exercised nil receivers and exact outputs in the shared fixture.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,108 profiles per declaration: 108 fixed nil, tree identity, raw bytes and integer boundaries, plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects node and tree identity to tags. The native check compares live pointers and changes the copy name. Concrete addresses, string storage identity, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/IdentifierNode.lean) · [Comparison](../../../../../difftest/text/template/parse/identifier-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/identifier-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=IdentifierNode.Copy
```
