# Independent review of `text/template/parse.elseNode.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `340a540ec7e0484a80a55f97f921d4036e0e0a249545b285ade54ef08d1aafb3`

String concatenates the raw delimiters and the literal else keyword. The control rejected hard-coded default delimiters.

The Lean theorem matches the pinned Go branch behavior, including the applicable nil cases. The native in-package comparison passed 51,048 profiles per method, including 48 fixed cases and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The scope projects pointer identities and excludes allocation failures, copied builders, concurrency, and panic payloads where applicable.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ElseNode.lean) · [Comparison](../../../../../difftest/text/template/parse/else-node/check.go) · [Control](../../../../../difftest/text/template/parse/else-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=elseNode.String
```
