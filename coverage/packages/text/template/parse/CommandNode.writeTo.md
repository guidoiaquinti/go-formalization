# Independent review of `text/template/parse.CommandNode.writeTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `f7f225abef25dedf36cbf8b1d83d1fa3dc7490749d8078830d26385c4bb1400c`

Appends delegated argument output with a space before every subsequent argument and parentheses around pipe arguments. Preserves already written bytes on failure and stops before later writes. A nil command receiver panics.

The independent native control rejected a mutant that wrote a deferred close after a late pipeline failure. The shared fixture checks exact child-call order and returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,120 profiles per declaration: 120 fixed shape, nil and delegation cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes and delegated argument rendering. Proves the exact result for all successful append-style delegates and the partial bytes for a failing first delegate. Later failure behavior is source-shaped and compared natively. Nested rendering semantics, copied builders, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/CommandNode.lean) · [Comparison](../../../../../difftest/text/template/parse/command-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/command-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=CommandNode.writeTo
```
