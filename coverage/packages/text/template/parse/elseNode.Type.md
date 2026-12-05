# Independent review of `text/template/parse.elseNode.Type`

**Verdict: FAITHFUL**

Evidence SHA-256: `6523bf12c2946c0be8c78f086809b4c303fdc55174b2eec3aed9680de8547a7d`

Type returns the canonical tag even on a typed nil receiver. The control rejected a wrong constant.

The Lean theorem matches the pinned Go branch behavior, including the applicable nil cases. The native in-package comparison passed 51,048 profiles per method, including 48 fixed cases and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The scope projects pointer identities and excludes allocation failures, copied builders, concurrency, and panic payloads where applicable.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ElseNode.lean) · [Comparison](../../../../../difftest/text/template/parse/else-node/check.go) · [Control](../../../../../difftest/text/template/parse/else-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=elseNode.Type
```
