# Independent review of `go/doc/comment.isName`

**Verdict: FAITHFUL**

Evidence SHA-256: `c23e5e4cd20957bb530b2a51863d38db263ca4913224e13aa3997e83a4351246`

Independent revalidation checked the pinned source and registered theorems. The scoped comparison passed its 117,851-profile bundle and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

Lean proves full nonempty identifier consumption and Unicode uppercase membership for the first rune. The native control distinguishes titlecase, lowercase, underscore and an uppercase non-ASCII letter. The comparison passed 117,851 profiles, including every byte string of length zero through two. PCG seed pairs were (17,0), (103,0), and (2027,0).

Pinned Go 1.27.0 on Darwin arm64. Models arbitrary raw string bytes, including malformed UTF-8. The theorem characterizes full consumption using the equivalent ASCII range scan and reuses the pinned UTF-8 decoder and Unicode category models.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/Identifier.lean) · [Comparison](../../../../../difftest/go/doc/comment/identifier/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/lexical-review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=isName
```
