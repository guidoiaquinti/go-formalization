# Independent review of `text/template/parse.PipeNode.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `452baf1cca6d90abd739ee6206b6e000b0012870fba26905c266ae7398ed9346`

Uses a fresh empty builder to return the same bytes as writeTo or propagate its panic.

The independent native control rejected a mutant that rendered assignment as declaration. The shared fixture checks child order and returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,192 profiles per declaration: 192 fixed shape, nil and delegation cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes and delegated child rendering. Nested rendering semantics, copied builders, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/PipeNode.lean) · [Comparison](../../../../../difftest/text/template/parse/pipe-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/pipe-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=PipeNode.String
```
