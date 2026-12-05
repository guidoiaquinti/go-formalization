# Independent review of `text/template/parse.PipeNode.writeTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `172db3c4030d617d54d2cf1fbd374d50a6fce8fc4ebaf577dd53db7a81bbe9c9`

Appends declarations separated by comma-space, then the assignment or declaration marker if there were declarations, then commands separated by space-pipe-space. Retains earlier writes and stops upon failure. A nil pipeline receiver panics.

The independent native control rejected a mutant that buffered writes and lost partial output after a later command panic. The shared fixture checks child order and returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,192 profiles per declaration: 192 fixed shape, nil and delegation cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes and delegated child rendering. Proves exact output for successful append-style delegates and partial bytes for a failing first declaration. Other failure behavior is source-shaped and compared natively. Nested rendering semantics, copied builders, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/PipeNode.lean) · [Comparison](../../../../../difftest/text/template/parse/pipe-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/pipe-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=PipeNode.writeTo
```
