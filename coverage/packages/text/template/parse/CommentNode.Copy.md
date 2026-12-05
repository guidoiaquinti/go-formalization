# Independent review of `text/template/parse.CommentNode.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `d1c46430b1b9d56cf313074b90c5f25d3a709af8d9ca4ca93f4ab16009cefa3c`

A nil comment receiver panics. Otherwise returns a fresh comment with the canonical NodeComment tag and unchanged position, tree pointer (including nil), and raw text.

The native control rejected retaining the input node tag. It also checked fresh copy identity and preservation of raw text, position, and tree.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,032 profiles per declaration: 32 fixed nil, delimiter, raw byte and integer boundary profiles plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects node and tree identity to tags. The native check compares live pointers and changes the copy text to check independence. Concrete addresses, string storage identity, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/CommentNode.lean) · [Comparison](../../../../../difftest/text/template/parse/comment-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/comment-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=CommentNode.Copy
```
