# Independent review of `text/template/parse.PipeNode.append`

**Verdict: FAITHFUL**

Evidence SHA-256: `dc1ec0aa1060ac3fe602da86fd38910570428b74e887a93c5261a85e14ea66ac`

Appends the exact command pointer, including nil, to Cmds without changing existing commands, declarations or other metadata. A nil pipeline receiver panics.

The independent native control rejected a mutant that dropped a nil command. The shared fixture checks child order and returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,192 profiles per declaration: 192 fixed shape, nil and delegation cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects command and receiver identity and observes native identity and slices by contents and nilness. Slice aliasing, capacity, allocation failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/PipeNode.lean) · [Comparison](../../../../../difftest/text/template/parse/pipe-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/pipe-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=PipeNode.append
```
