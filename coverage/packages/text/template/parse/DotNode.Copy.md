# Independent review of `text/template/parse.DotNode.Copy`

**Verdict: FAITHFUL**

The pinned helper creates a new `DotNode`, retaining the exact tree pointer and position while assigning the canonical `NodeDot` tag. Neither helper dereferences a nil tree. The Lean theorem supplies these fields and the fresh-node marker, and represents a nil-receiver panic by no result. The native fixture checks concrete result type and identity. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/text/template/parse/node.go#L456) · [Model](../../../../../lean/GoLean/Text/Template/Parse/LiteralNodes.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed all 60,240 profiles per literal node. The fixed domain has 240 profiles. The sampled domain uses 20,000 profiles per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The comparison checks the ten method results, including the typed nil cases. [Comparison](../../../../../difftest/text/template/parse/literal-nodes/check.go)

The independent control passed three native profiles and rejected each of ten single-method source mutations with an exact result witness. Returning the original receiver keeps the noncanonical embedded tag 6 and fails freshness. [Reviewer control](controls/LiteralNodes/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=DotNode.Copy
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/text/template/parse/controls/LiteralNodes/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `ede69a52a0c28ce36e879a0c0812ca93916dd105b74fa4a327cf246c86a0d4f2`
