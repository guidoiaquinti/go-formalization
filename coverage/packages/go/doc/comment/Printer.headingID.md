# Independent review of `go/doc/comment.Printer.headingID`

**Verdict: FAITHFUL**

The pinned method inspects the printer field, delegates to the heading's default ID when the field is nil, and otherwise returns exactly one callback application with the same heading argument. The three Lean theorems characterize a nil printer, default dispatch with a missing or present heading, and arbitrary callback outcomes including panic. The model records the passed heading projection and callback count. Native tests check pointer identity, mutation of the printer callback field during invocation, and the propagated panic payload. The default branch relies on the registered finite, acyclic heading model, and the native comparison uses one Plain text node. [Model](../../../../../lean/GoLean/Go/Doc/Comment/HeadingID.lean)

Pinned Go 1.27.0, darwin/arm64, and the compiled Lean oracle agreed on 60,064 profiles. The comparison covers 64 fixed dispatch combinations and 20,000 sampled profiles from each PCG seed pair (17,0), (103,0), and (2027,0). [Comparison](../../../../../difftest/go/doc/comment/heading-id/check.go)

The independent control runs two benign heading cases in the pinned package. A printer with no callback returns `hdr-Go_Doc`; a custom callback receives the original heading and returns `topic`. Forcing default dispatch on a printer with a callback produced the default ID and zero calls where the fixture expected one call and `topic`. Passing nil in place of the original heading triggered the pointer assertion. The control checks the exact failure witness for each overlay. [Reviewer control](controls/HeadingID/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=Printer.headingID
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/go/doc/comment/controls/HeadingID/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `42c75ccf64f974b89acd3d387eb6def226f5523f9a0ba8e7eb7191c22398e8bb`

Independent revalidation checked the pinned source and registered theorem, and passed 60,064 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

Independent revalidation confirmed the pinned source, theorem and control scopes. The current scoped driver and reviewer control passed.
