# Independent review of `text/template/parse.BoolNode.tree`

**Verdict: FAITHFUL**

Go reads the tree field without modifying the node or resolving tree names. The Lean theorem distinguishes a missing receiver from a present receiver holding a nil tree. The fixture checks actual pointer equality and can distinguish two different trees whose names are the same. Panic payload and allocation internals are outside this review. [Model](../../../../../lean/GoLean/Text/Template/Parse/BoolNode.lean)

On pinned Go 1.27.0, darwin/arm64, the shared exact-method comparison passed 60,360 profiles for this method. These include 360 fixed cases and 20,000 sampled cases per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The fixed cases include nils, a noncanonical node tag, tree identity, and valid builders with arbitrary byte prefixes. [Comparison](../../../../../difftest/text/template/parse/bool-node/check.go)

The independent reviewer control uses four fixed profiles against the pinned source and checks exact failure witnesses for four isolated source mutations. Returning nil unconditionally loses the expected tree identity 1. [Reviewer control](controls/BoolNode/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=BoolNode.tree
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/text/template/parse/controls/BoolNode/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `e3186c6093a84c9cf87dde362ccee4382283c8cfe63171725442efd18c26fb67`
