# Independent review of `text/template/parse.NilNode.writeTo`

**Verdict: FAITHFUL**

The pinned method appends the constant `nil` to its builder. The theorem preserves every prior byte, includes a typed nil receiver, and represents the nil-builder panic by no result. Only ordinary valid builders are in scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/text/template/parse/node.go#L482) · [Model](../../../../../lean/GoLean/Text/Template/Parse/LiteralNodes.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed all 60,240 profiles per literal node. The fixed domain has 240 profiles. The sampled domain uses 20,000 profiles per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The comparison checks the ten method results, including the typed nil cases. [Comparison](../../../../../difftest/text/template/parse/literal-nodes/check.go)

The independent control passed three native profiles and rejected each of ten single-method source mutations with an exact result witness. Resetting the builder loses the existing bytes `ff00`. [Reviewer control](controls/LiteralNodes/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=NilNode.writeTo
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/text/template/parse/controls/LiteralNodes/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `fe8092b640c97603d5f8a41d8329ba753dbdafd54264db6f2e1cb4d54970070f`
