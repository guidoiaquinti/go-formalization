# Independent review of `text/template/parse.ActionNode.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `041e2bf3e2fa809210be166aee59d10263661c5a5e4915c9b706436b768c62ef`

A nil action panics. Otherwise returns a fresh action with canonical tag, original position, line and tree (even nil), and the delegated pipeline copy or nil. A copy delegate panic propagates.

The native control rejected retaining the input pipeline instead of the delegated copy. It checked the replacement pointer, canonical tag, retained tree and fixed metadata, and nil pipeline behavior.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,128 profiles per declaration: 128 fixed nil, delimiter, delegated failure and integer boundary cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects node, tree and pipeline identities. The actual PipeNode.CopyPipe is exercised with a command child that records copy invocation and may panic. Recursive pipeline semantics, concrete addresses, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ActionNode.lean) · [Comparison](../../../../../difftest/text/template/parse/action-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/action-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ActionNode.Copy
```
