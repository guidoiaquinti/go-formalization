# Independent review of `go/doc/comment.writeNL`

**Verdict: FAITHFUL**

The pinned helper scans the visible buffer backward, truncates the trailing run of ASCII spaces and tabs, and appends exactly one LF byte. The theorem expresses that operation by reversing and dropping the same run and applies to all visible buffers. An absent buffer represents the nil receiver panic. The native fixture checks live buffers with a nonzero read offset. Consumed bytes, capacity, allocation, and panic payload are outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/doc/comment/text.go#L68) · [Model](../../../../../lean/GoLean/Go/Doc/Comment/LineLayout.lean)

The shared comparison passed all 60,272 profiles per declaration on Go 1.27.0, darwin/arm64. The 272 fixed profiles include all singleton byte values and empty input, with nil and nonnil buffer cases. The comparison also checks 20,000 profiles per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. [Comparison](../../../../../difftest/go/doc/comment/line-layout/check.go)

The shared control runs four fixed profiles against pinned Go and requires each source mutation to fail at its exact witness. Trimming only ASCII spaces leaves the trailing tab and space in `097820090a` for input `09782009`. Pinned Go returns `09780a`. [Reviewer control](controls/LineLayout/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=writeNL
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/go/doc/comment/controls/LineLayout/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `d9d8ebb0df52cdbfa615bacdbba2caf7a3e7bb9318f67816768068496e77a120`

Independent revalidation checked the pinned source and registered theorem, and passed 60,272 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
