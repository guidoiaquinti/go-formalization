# Independent review of `text/template/parse.BranchNode.tree`

**Verdict: FAITHFUL**

Evidence SHA-256: `35005f4f44c25570c602748a74a1d34b360bc7dd06a374bf726f5fe780c84ddc`

Returns the exact tree pointer including nil. A nil branch receiver panics.

The independent native control rejected a mutant that reused a structurally equal but different tree pointer. The shared fixture checks wrapper tags and exact returned or retained state.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,320 profiles per declaration: 320 fixed tag, nil, and delegate cases plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects tree pointer identity to a tag. Concrete addresses, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/BranchNode.lean) · [Comparison](../../../../../difftest/text/template/parse/branch-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/branch-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=BranchNode.tree
```
