# Independent review of `go/doc/comment.listMarker`

**Verdict: FAITHFUL**

Evidence SHA-256: `f2d4775b17c85bdce78c6ad4e9b6670a558e41042a37c28e7e2e383fc3afb1fd`

Independent revalidation checked the pinned source and registered theorems. The scoped comparison passed its 51,305-profile bundle and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537.

Lean proves exactly which bullet or maximal ASCII digit run and delimiter is accepted, with the original remainder following outer trim. The review checks ASCII separator whitespace versus Unicode space and exact preserved rest bytes. Lean rejected omitting the remainder check. The comparison passed 51,305 profiles, including 1,305 boundaries and seeds 17, 2718, and 65537.

Pinned Go 1.27.0 on Darwin arm64. The model uses pinned raw-byte TrimSpace and UTF-8 decoding and abstracts allocation and string storage identity. The theorem characterizes both recognition branches and exact returned bytes relative to the delegated helpers. Native differential tests their composition.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/ListMarker.lean) · [Comparison](../../../../../difftest/go/doc/comment/list-marker/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/lexical-review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=listMarker
```
