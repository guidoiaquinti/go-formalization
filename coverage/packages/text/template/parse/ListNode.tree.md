# Independent review of `text/template/parse.ListNode.tree`

**Verdict: FAITHFUL**

Evidence SHA-256: `325fe09f9ee534e8bac36b7b50969788fcabfc9867863ce4daa5afbac56dd2f8`

Returns the exact tree pointer including nil. A nil list receiver panics.

The independent native control rejected a mutant that reused a structurally equal but different tree pointer. The shared fixture checks exact child-call order and returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,120 profiles per declaration: 120 fixed shape, nil and delegation cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects tree pointer identity to a tag. Concrete addresses, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ListNode.lean) · [Comparison](../../../../../difftest/text/template/parse/list-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/list-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ListNode.tree
```
