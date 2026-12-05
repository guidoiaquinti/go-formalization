# Independent review of `text/template/parse.FieldNode.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `ab58bff2c1e21822a70e9c818ad0b68910d6e1d3e9d0efbcc0071d2326514f0d`

Returns each raw identifier preceded by a period, in slice order, with a fresh empty builder. A nil receiver panics.

The native control rejected dropping the leading period and checked exact raw identifier bytes.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,144 profiles per declaration: 144 fixed nil, raw bytes and integer boundary profiles plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes over raw bytes. Allocation failure, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/FieldNode.lean) · [Comparison](../../../../../difftest/text/template/parse/field-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/field-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=FieldNode.String
```
