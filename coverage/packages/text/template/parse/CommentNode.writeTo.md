# Independent review of `text/template/parse.CommentNode.writeTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `849ee8b69382d6d2b595f307a59d66dc24badfe9d0c7c837524ab8e2e7f53b70`

Appends the left delimiter, raw text and right delimiter to the existing builder contents. A nil receiver, tree or builder panics before any writes.

The native control rejected clearing the existing builder prefix. It checked the exact appended bytes and nil input behavior.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,032 profiles per declaration: 32 fixed nil, delimiter, raw byte and integer boundary profiles plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes over raw bytes. Copied builders, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/CommentNode.lean) · [Comparison](../../../../../difftest/text/template/parse/comment-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/comment-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=CommentNode.writeTo
```
