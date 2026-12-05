# Independent review of `go/doc/comment.ident`

**Verdict: FAITHFUL**

Evidence SHA-256: `3f052ae6b0e329dfda7c633ab3be56b45496748b2e3ede5353e3c834b14ff8ee`

Independent revalidation checked the pinned source and registered theorems. The scoped comparison passed 117,851 profiles and the registered control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0. The general theorem proves the returned prefix is valid and at least as long as every valid prefix, and extra scan fuel leaves its length unchanged.

Lean proves the prefix scanner’s exact ASCII digit rule, UTF-8 delegate behavior, cursor bound and nonempty success. The control checks leading digits, non-ASCII digits, punctuation, and invalid bytes. Lean rejected allowing an ASCII digit at the start. The comparison passed 117,851 profiles, including every byte string of length zero through two. PCG seed pairs were (17,0), (103,0), and (2027,0).

Pinned Go 1.27.0 on Darwin arm64. Models arbitrary raw string bytes, including malformed UTF-8. Reuses the pinned UTF-8 decoder and Unicode letter classification. Lean proves an equivalent ASCII range scan, a cursor bound and agreement of success with a nonempty prefix. String storage identity is outside scope.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/Identifier.lean) · [Comparison](../../../../../difftest/go/doc/comment/identifier/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/lexical-review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=ident
```
