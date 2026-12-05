# Independent review of `text/template/parse.PipeNode.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `bc9ca5bd649693ae82b2624837d9d621f5fc3bdb143532939c4999e2431449e4`

Delegates to CopyPipe and returns the result as Node. A nil receiver returns a Node interface holding a typed-nil *PipeNode.

The independent native control rejected a mutant that returned an untyped nil interface. The shared fixture checks child order and returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,192 profiles per declaration: 192 fixed shape, nil and delegation cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Proves wrapper composition relative to the modeled CopyPipe. Native checks distinguish a nil concrete pointer from a typed-nil Node interface. Nested child copy semantics, allocation, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/PipeNode.lean) · [Comparison](../../../../../difftest/text/template/parse/pipe-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/pipe-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=PipeNode.Copy
```
