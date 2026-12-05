# Independent review of `go/doc/comment.parseDoc.oldHeading`

**Verdict: FAITHFUL**

Evidence SHA-256: `3d8c4723f7be6a25d758ffcac0dc13a4b7ae838a908d1777362aa3798f6bd6e5`

Independent revalidation checked the pinned source and registered theorems. The scoped comparison passed its 50,780-profile bundle and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537.

The pinned method ignores the receiver and returns one Plain node containing the original line after TrimSpace. The theorem covers all line values relative to TrimSpace. Native review checks a nil receiver and mixed Unicode whitespace. The comparison passed 50,780 profiles including 780 boundaries and seeds 17, 2718, and 65537.

Pinned Go 1.27.0 on Darwin arm64. The theorem models the Heading variant, node count and trimmed byte content using the pinned TrimSpace model. Native comparisons check the shape, exact bytes and receiver independence. Allocation identity and parser operations outside this declaration are outside scope.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/OldHeading.lean) · [Comparison](../../../../../difftest/go/doc/comment/old-heading/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/block-construction-review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=parseDoc.oldHeading
```
