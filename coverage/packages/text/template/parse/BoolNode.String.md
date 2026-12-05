# Independent review of `text/template/parse.BoolNode.String`

**Verdict: FAITHFUL**

Go reads the Boolean field and returns lowercase ASCII true or false. The Lean theorem states these exact strings for both values regardless of other fields and uses none for the nil receiver panic. Panic payload and allocation internals are outside this review. [Model](../../../../../lean/GoLean/Text/Template/Parse/BoolNode.lean)

On pinned Go 1.27.0, darwin/arm64, the shared exact-method comparison passed 60,360 profiles for this method. These include 360 fixed cases and 20,000 sampled cases per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The fixed cases include nils, a noncanonical node tag, tree identity, and valid builders with arbitrary byte prefixes. [Comparison](../../../../../difftest/text/template/parse/bool-node/check.go)

The independent reviewer control uses four fixed profiles against the pinned source and checks exact failure witnesses for four isolated source mutations. Negating the Boolean condition yields true for a node whose stored Boolean is false. [Reviewer control](controls/BoolNode/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=BoolNode.String
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/text/template/parse/controls/BoolNode/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `c28c63aa36dadb1592f85124f3af9b7e41e94e6cd2e8641d4b8e5f21331f6b1c`
