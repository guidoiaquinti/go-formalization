# Independent review of `text/template/parse.ListNode.append`

**Verdict: FAITHFUL**

Evidence SHA-256: `1eb7beabf0ac94a4605a557ab3bfebe9136db7619d51894f13e5ef7beccb3996`

Appends the exact child interface to the receiver Nodes, preserving earlier child order and other metadata. A nil list receiver panics.

The independent native control rejected a mutant that dropped a nil child. The shared fixture checks exact child-call order and returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,120 profiles per declaration: 120 fixed shape, nil and delegation cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects child and receiver identity, including nil and typed-nil interface values; observes native identity and slices by contents and nilness. Slice aliasing, capacity, allocation failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ListNode.lean) · [Comparison](../../../../../difftest/text/template/parse/list-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/list-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ListNode.append
```
