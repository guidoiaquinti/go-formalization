# Independent review of `text/template/parse.ListNode.writeTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `2574ec3a02d122dc63e5ed3ab738e3764a93cda3a889c8a89ec93ab571f275bc`

Appends delegated child output in order without separators, retaining already written bytes on failure and skipping later children. A nil list receiver panics.

The independent native control rejected a mutant that buffered writes and lost partial output after a later child panic. The shared fixture checks exact child-call order and returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,120 profiles per declaration: 120 fixed shape, nil and delegation cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes and delegated child rendering. Proves exact output for successful append-style delegates and partial bytes for a failing first delegate. Later failure behavior is source-shaped and compared natively. Nested rendering semantics, copied builders, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ListNode.lean) · [Comparison](../../../../../difftest/text/template/parse/list-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/list-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ListNode.writeTo
```
