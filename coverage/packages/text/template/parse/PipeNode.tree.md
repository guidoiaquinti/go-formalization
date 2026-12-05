# Independent review of `text/template/parse.PipeNode.tree`

**Verdict: FAITHFUL**

Evidence SHA-256: `89f44714c0d19ce90f0784c9b7b68544ae70dc8270b21ba0e1735e8f740e072f`

Returns the exact tree pointer including nil. A nil pipeline receiver panics.

The independent native control rejected a mutant that reused a structurally equal but different tree pointer. The shared fixture checks child order and returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,192 profiles per declaration: 192 fixed shape, nil and delegation cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects tree pointer identity to a tag. Concrete addresses, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/PipeNode.lean) · [Comparison](../../../../../difftest/text/template/parse/pipe-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/pipe-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=PipeNode.tree
```
