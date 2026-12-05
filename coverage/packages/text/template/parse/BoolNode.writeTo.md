# Independent review of `text/template/parse.BoolNode.writeTo`

**Verdict: FAITHFUL**

Go writes the String result to the supplied builder. The Lean theorem gives the exact output bytes for both Boolean values, preserves every existing byte, and models a nil receiver or builder as panic. The native scope is ordinary valid builders. Panic payload and allocation internals are outside this review. [Model](../../../../../lean/GoLean/Text/Template/Parse/BoolNode.lean)

On pinned Go 1.27.0, darwin/arm64, the shared exact-method comparison passed 60,360 profiles for this method. These include 360 fixed cases and 20,000 sampled cases per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The fixed cases include nils, a noncanonical node tag, tree identity, and valid builders with arbitrary byte prefixes. [Comparison](../../../../../difftest/text/template/parse/bool-node/check.go)

The independent reviewer control uses four fixed profiles against the pinned source and checks exact failure witnesses for four isolated source mutations. Resetting the builders before writing produces only the bytes for false, dropping the expected raw prefix ff00. [Reviewer control](controls/BoolNode/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=BoolNode.writeTo
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/text/template/parse/controls/BoolNode/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `245aaf9d858a5266f1a44642271f21d28c6ac7c1c2e4f449fbffa92345b2c53c`
