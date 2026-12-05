# Independent review of `text/template/parse.ActionNode.writeTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `0b2f225db87bff371ab8742997add4ad677b8ff3fee84337f31ce6dce0c3cb61`

Appends the left delimiter, delegates pipeline rendering, and appends the right delimiter only on success. A nil receiver, tree or builder panics before any writes. A nil pipeline panics after the left delimiter. Partial delegated writes survive a panic.

The native control rejected writing a deferred right delimiter after delegate panic. It checked custom delimiter bytes and partial writes. The builder is projected to bytes and panic occurrence.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,128 profiles per declaration: 128 fixed nil, delimiter, delegated failure and integer boundary cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes and an abstract pipeline operation. The native check exercises a real pipeline with a recording child writer that may write then panic. Recursive pipeline semantics, copied builders, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ActionNode.lean) · [Comparison](../../../../../difftest/text/template/parse/action-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/action-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ActionNode.writeTo
```
