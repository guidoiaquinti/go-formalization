# Independent review of `text/template/parse.VariableNode.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `4f8c0f4ecb683d15442132939ace6093fdf3794e0eaa65f838c27826595ac0c0`

Returns the raw identifiers joined by periods in slice order, with no period before the first identifier. A nil variable receiver panics.

The native control rejected adding a leading period. It checked non-UTF-8 raw bytes and retained empty components.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,144 profiles per declaration: 144 fixed nil, raw bytes and integer boundary profiles plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes over raw bytes. Allocation failure, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/VariableNode.lean) · [Comparison](../../../../../difftest/text/template/parse/variable-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/variable-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=VariableNode.String
```
