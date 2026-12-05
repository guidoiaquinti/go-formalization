# Independent review of `text/template/parse.CommentNode.tree`

**Verdict: FAITHFUL**

Evidence SHA-256: `a15b52d68bcf50148b6a2b108f4421e129040360d85b38ba1d77bdb29298edb9`

Returns the exact tree pointer including nil. A nil comment receiver panics.

The native control rejected returning a clone of the receiver tree. The check covers absent trees and nil receivers.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,032 profiles per declaration: 32 fixed nil, delimiter, raw byte and integer boundary profiles plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects tree pointer identity to a tag. Concrete addresses, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/CommentNode.lean) · [Comparison](../../../../../difftest/text/template/parse/comment-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/comment-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=CommentNode.tree
```
