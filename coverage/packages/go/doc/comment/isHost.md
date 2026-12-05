# Independent review of `go/doc/comment.isHost`

**Verdict: FAITHFUL**

The independent review checked the two unsigned shift lanes, including byte-width subtraction of 64 before shifting the high lane. The theorem characterizes the exact letters, digits and punctuation accepted for every byte. The exhaustive 256-byte comparison and shared 11-fixture control passed. Folding off the high bit wrongly accepts 0xc1.

The registered comparison and control passed on Go 1.27.0 darwin/arm64. [Model](../../../../../lean/GoLean/Go/Doc/Comment/URLBytes.lean) · [Comparison](../../../../../difftest/go/doc/comment/url-bytes/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/url-bytes/review/main.go)

Evidence SHA-256: `a01a2577eb7a3d37bb18e9c5cfac6a7aa44d45bd875ceb7f9752e7ae74379dd1`

Independent revalidation checked the pinned source and registered theorems. The scoped comparison passed its 256-profile bundle and the registered reviewer control on Go 1.27.0 darwin/arm64.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
