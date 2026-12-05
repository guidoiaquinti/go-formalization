# Independent review of `go/doc/comment.leadingSpace`

**Verdict: FAITHFUL**

The pinned loop advances a byte index until the first byte other than space or tab or until the string ends. The Lean theorem equates the recursive result with the maximal prefix selected by that two-byte predicate. The proof covers byte contents, including malformed UTF-8. String header identity and storage are outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/doc/comment/parse.go#L558) · [Model](../../../../../lean/GoLean/Go/Doc/Comment/LineLayout.lean)

The shared comparison passed all 60,272 profiles per declaration on Go 1.27.0, darwin/arm64. The 272 fixed profiles include all singleton byte values and empty input, with nil and nonnil buffer cases. The comparison also checks 20,000 profiles per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. [Comparison](../../../../../difftest/go/doc/comment/line-layout/check.go)

The shared control runs four fixed profiles against pinned Go and requires each source mutation to fail at its exact witness. Removing tab recognition returns the empty prefix for `09782009`, where pinned Go returns `09`. [Reviewer control](controls/LineLayout/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=leadingSpace
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/go/doc/comment/controls/LineLayout/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `6c1a9cba571c87efd526625a1fcd0d7d56fb1348c820927c584027c70dcf0cf6`

Independent revalidation checked the pinned source and registered theorem, and passed 60,272 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
