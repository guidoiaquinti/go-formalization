# Independent review of `text/template/parse.WithNode.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `93c5061bb740f8a218bb987384024c081bc80c4345c82e87318d03c1a71b6809`

Constructs a fresh WithNode with its canonical tag and unchanged position, line and tree. Delegates copying first to Pipe, then List, then ElseList, preserving nil children and all delegated effects through the first panic. A nil receiver panics.

The independent native control rejected copying the else child before the main body. It also checked exact delegate order and panic cutoff, fresh wrapper and child identities, and nil handling. Delegate effects are modeled without changes to the outer branch fields.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,180 profiles per declaration: 180 fixed tag, nil, and delegate cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects node, tree and child pointer identities and delegate effects. The native check compares the concrete wrapper type, copied pointer identities and command/list child copy traces. Recursive child copy semantics, allocation failure, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ConcreteBranchCopy.lean) · [Comparison](../../../../../difftest/text/template/parse/concrete-branch-copy/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/concrete-branch-copy/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=WithNode.Copy
```
