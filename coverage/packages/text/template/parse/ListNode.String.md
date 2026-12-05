# Independent review of `text/template/parse.ListNode.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `afe6230d12d5593cadde8316bc8d009505318ba683f7574d9a1c6d2353167609`

Uses a fresh empty builder to return the concatenated child renderings without adding separators, propagating rendering failures.

The independent native control rejected a mutant that inserted separators between children. The shared fixture checks exact child-call order and returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,120 profiles per declaration: 120 fixed shape, nil and delegation cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes and delegated child rendering. Native tests exercise ordinary and typed-nil pipes, nil/no-op children and delegated writes and panics. Nested rendering semantics, copied builders, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ListNode.lean) · [Comparison](../../../../../difftest/text/template/parse/list-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/list-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ListNode.String
```
