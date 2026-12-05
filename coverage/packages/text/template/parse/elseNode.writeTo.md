# Independent review of `text/template/parse.elseNode.writeTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `dc38b802c27a50109d43fd2b03f24ab5d064b668732b2adb55f13a9ca209ea4a`

The method appends the rendered bytes to the builder. The control rejected clearing the existing prefix.

The Lean theorem matches the pinned Go branch behavior, including the applicable nil cases. The native in-package comparison passed 51,048 profiles per method, including 48 fixed cases and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The scope projects pointer identities and excludes allocation failures, copied builders, concurrency, and panic payloads where applicable.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ElseNode.lean) · [Comparison](../../../../../difftest/text/template/parse/else-node/check.go) · [Control](../../../../../difftest/text/template/parse/else-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=elseNode.writeTo
```
