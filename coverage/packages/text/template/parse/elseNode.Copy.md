# Independent review of `text/template/parse.elseNode.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `2935d046140e0439072f0bdabb058ca5bf71940ef4492f52153597b4ff5a98cb`

Copy preserves position, line, and tree pointer while returning a fresh node with the canonical tag. The control rejected a clone that retained the stored tag.

The Lean theorem matches the pinned Go branch behavior, including the applicable nil cases. The native in-package comparison passed 51,048 profiles per method, including 48 fixed cases and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The scope projects pointer identities and excludes allocation failures, copied builders, concurrency, and panic payloads where applicable.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ElseNode.lean) · [Comparison](../../../../../difftest/text/template/parse/else-node/check.go) · [Control](../../../../../difftest/text/template/parse/else-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=elseNode.Copy
```
