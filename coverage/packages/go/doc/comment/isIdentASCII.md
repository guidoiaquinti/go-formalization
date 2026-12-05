# Independent review of `go/doc/comment.isIdentASCII`

**Verdict: FAITHFUL**

The pinned source builds the ASCII letter, digit, and underscore bitmap and checks its two halves with unsigned 64-bit shifts. The Lean model preserves both shifts and the unsigned byte subtraction for the high-half shift, including when that subtraction wraps. The bitvector theorem proves that the bitmap test is true exactly in the stated ASCII intervals or at underscore, for all 256 byte values. Identifier-leading positions and token classification are outside the claim. [Model](../../../../../lean/GoLean/Go/Doc/Comment/LexicalBytes.lean)

The differential comparison passed all 256 values on pinned Go 1.27.0, darwin/arm64. The Go fixture compares the function with a literal set of accepted bytes. The driver compares Lean with the explicit range predicate. [Comparison](../../../../../difftest/go/doc/comment/lexical-bytes/check.go)

The shared control exercises four identifier byte cases and four prefix cases against pinned Go. Removing the underscore bit makes the result false for byte 95. The control checks that the pinned source accepts it and that this mutation fails with the exact input and outcome. [Reviewer control](controls/LexicalBytes/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=isIdentASCII
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/go/doc/comment/controls/LexicalBytes/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `78a958fb63cb455b67583615045045fee0334e73fb39d775841eb5356beeed70`

Independent revalidation checked the pinned source and registered theorem, and passed 256 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
