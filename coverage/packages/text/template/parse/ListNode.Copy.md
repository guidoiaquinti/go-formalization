# Independent review of `text/template/parse.ListNode.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `7bb65b4a01248e0f9d40265e30cae3771ca403b6270f8089601b28d77246c459`

Delegates to CopyList and returns the result as Node. A nil receiver returns a Node interface holding a typed-nil *ListNode.

The independent native control rejected a mutant that returned an untyped nil interface. The shared fixture checks exact child-call order and returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,120 profiles per declaration: 120 fixed shape, nil and delegation cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Proves wrapper composition relative to the modeled CopyList. Native checks distinguish a nil concrete pointer from a typed-nil Node interface. Nested child copy semantics, allocation, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ListNode.lean) · [Comparison](../../../../../difftest/text/template/parse/list-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/list-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ListNode.Copy
```
