# Independent review of `text/template/parse.CommentNode.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `d54dce97682c59b1ba89ad81541a4e1a6cf13cd985d987be9a1c4a55615200f1`

Returns the exact left delimiter, raw text and right delimiter in order using a fresh empty builder. A nil receiver or missing tree panics.

The native control rejected hard-coded delimiters and checked exact text bytes, including invalid UTF-8.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,032 profiles per declaration: 32 fixed nil, delimiter, raw byte and integer boundary profiles plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes over raw bytes. Allocation failure, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/CommentNode.lean) · [Comparison](../../../../../difftest/text/template/parse/comment-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/comment-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=CommentNode.String
```
