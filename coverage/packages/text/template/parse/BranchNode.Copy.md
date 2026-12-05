# Independent review of `text/template/parse.BranchNode.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `fd0759325cec3316099bd7cbae0af1b875493e0a02b385a8565ec7f97a9722b8`

Constructs a fresh IfNode, RangeNode or WithNode for the corresponding branch tag, preserving position, line, tree, pipeline and both list pointers. A nil receiver or unsupported branch tag panics.

The independent native control rejected a mutant that deep-copied a child. The shared fixture checks wrapper tags and exact returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,320 profiles per declaration: 320 fixed tag, nil, and delegate cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects node, tree and child pointer identities to tags. The native check compares the concrete wrapper type and live pointers, including nil. Allocation failure, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/BranchNode.lean) · [Comparison](../../../../../difftest/text/template/parse/branch-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/branch-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=BranchNode.Copy
```
