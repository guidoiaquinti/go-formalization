# Independent review of `text/template/parse.NilNode.Type`

**Verdict: FAITHFUL**

The pinned override returns `NodeNil` without consulting the embedded field. The Lean theorem fixes the pinned numeric tag 12 for every receiver, including nil. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/text/template/parse/node.go#L471) · [Model](../../../../../lean/GoLean/Text/Template/Parse/LiteralNodes.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed all 60,240 profiles per literal node. The fixed domain has 240 profiles. The sampled domain uses 20,000 profiles per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The comparison checks the ten method results, including the typed nil cases. [Comparison](../../../../../difftest/text/template/parse/literal-nodes/check.go)

The independent control passed three native profiles and rejected each of ten single-method source mutations with an exact result witness. Reading the embedded tag returns 6 on the noncanonical fixture. [Reviewer control](controls/LiteralNodes/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=NilNode.Type
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/text/template/parse/controls/LiteralNodes/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `c8665ba2ad2227a7bbecc866aa8ecdeaf8751b08ba4acf426633cad8ab91aee8`
