# Independent review of `text/template/parse.ListNode.CopyList`

**Verdict: FAITHFUL**

Evidence SHA-256: `eca5a73804dc23b6eb21015ca1472e81e88fa7929b898610a20c102e296bfb48`

Returns a nil pointer for a nil receiver. Otherwise constructs a fresh canonical list with the original position and tree and appends the results of child copies in order. A delegated panic propagates; no children leaves nil Nodes.

The independent native control rejected a mutant that shallow-copied child nodes. The shared fixture checks exact child-call order and returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,120 profiles per declaration: 120 fixed shape, nil and delegation cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects node, tree and child interface identities to tags. Proves composition relative to child Copy. The fixture exercises nil interfaces, typed-nil nodes, real pipes, and hooked Copy results and failures. Allocation, capacities, nested copy semantics, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ListNode.lean) · [Comparison](../../../../../difftest/text/template/parse/list-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/list-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ListNode.CopyList
```
