# Independent review of `text/template/parse.BoolNode.Copy`

**Verdict: FAITHFUL**

Go calls newBool using the stored tree pointer, position and Boolean. The constructor creates a fresh node with the canonical NodeBool tag. The Lean theorem states the same field values and a fresh-node marker. The native fixture checks concrete freshness, result type, and identity of equal-named trees. Nil trees are allowed because the constructor stores the pointer without dereferencing it. A nil node produces panic in Go and none in the model. Panic payload and allocation internals are outside this review. [Model](../../../../../lean/GoLean/Text/Template/Parse/BoolNode.lean)

On pinned Go 1.27.0, darwin/arm64, the shared exact-method comparison passed 60,360 profiles for this method. These include 360 fixed cases and 20,000 sampled cases per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The fixed cases include nils, a noncanonical node tag, tree identity, and valid builders with arbitrary byte prefixes. [Comparison](../../../../../difftest/text/template/parse/bool-node/check.go)

The independent reviewer control uses four fixed profiles against the pinned source and checks exact failure witnesses for four isolated source mutations. Returning the original node leaves tag 6 and reports no fresh identity, while the expected copy has tag 2 and a fresh identity. [Reviewer control](controls/BoolNode/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=BoolNode.Copy
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/text/template/parse/controls/BoolNode/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `e833db539a6b6ba0bafe5c3f2dade755594e8617d77eb744ac06c2f997baa5b2`
