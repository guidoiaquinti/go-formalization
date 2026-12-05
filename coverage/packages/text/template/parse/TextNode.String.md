# Independent review of `text/template/parse.TextNode.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `ab459f08affc1284b5251695547e244560284f3c9ed853a7b69429be9dcb173a`

Returns exactly the text bytes under the package default format %s and the Go-quoted representation under the internal test override %q. Both formats treat nil and empty text slices alike. A nil text receiver panics.

The independent native control rejected a mutant that ignored the quoted format override. The shared fixture checks exact bytes and nil behavior.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,072 profiles per declaration: 72 fixed nil, Unicode, malformed byte, format and integer boundary profiles plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models the two pinned formats, delegating quoted output to the existing strconv.quote model. Other private format mutations, allocation, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/TextNode.lean) · [Comparison](../../../../../difftest/text/template/parse/text-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/text-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=TextNode.String
```
