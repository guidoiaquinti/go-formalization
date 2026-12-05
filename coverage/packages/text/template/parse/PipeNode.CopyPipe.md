# Independent review of `text/template/parse.PipeNode.CopyPipe`

**Verdict: FAITHFUL**

Evidence SHA-256: `76f29f1859c194af74c1661a5d276e4765cd7e427b01b7e464069d272f2cf36a`

Returns a nil pointer for a nil receiver. Otherwise constructs a fresh canonical pipeline with original position, line, tree and IsAssign, copies declarations before commands, and propagates a delegated panic. Decl is always nonnil in a successful copy; Cmds is nil if there are no commands.

The independent native control rejected a mutant that shallow-copied declarations. The shared fixture checks child order and returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,192 profiles per declaration: 192 fixed shape, nil and delegation cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects node and tree identity and models delegated declaration and command copies. Native checks use actual VariableNode and CommandNode, including malformed nil declarations, nil commands, and a hooked command argument. Allocation, capacities, nested copy semantics, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/PipeNode.lean) · [Comparison](../../../../../difftest/text/template/parse/pipe-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/pipe-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=PipeNode.CopyPipe
```
