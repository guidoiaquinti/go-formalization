# Independent review of `text/template/parse.NilNode.tree`

**Verdict: FAITHFUL**

The pinned method accesses the stored tree pointer. The theorem distinguishes no receiver from a receiver storing a nil pointer, and preserves every nonnil tree token. The native fixture uses different pointers to equal-named trees. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/text/template/parse/node.go#L486) · [Model](../../../../../lean/GoLean/Text/Template/Parse/LiteralNodes.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed all 60,240 profiles per literal node. The fixed domain has 240 profiles. The sampled domain uses 20,000 profiles per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The comparison checks the ten method results, including the typed nil cases. [Comparison](../../../../../difftest/text/template/parse/literal-nodes/check.go)

The independent control passed three native profiles and rejected each of ten single-method source mutations with an exact result witness. Returning nil loses the tree pointer with token 1. [Reviewer control](controls/LiteralNodes/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=NilNode.tree
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/text/template/parse/controls/LiteralNodes/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `22797e3f24d3016f972fcb6b77b1b0b77c4eeb88dac3da55cc77c4d8c929c4c6`
