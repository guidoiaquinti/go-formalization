# Independent review of `go/doc/comment.Heading.DefaultID`

**Verdict: FAITHFUL**

The pinned source flattens plain and italic text and recursively visits link labels before trimming the combined bytes. The Lean model follows that order, so adjacent nodes may contribute bytes to the same UTF-8 rune. The theorem characterizes the complete result using the modeled flattening, trim, and rune decoding. It proves that the identifier bitmap agrees with the arithmetic ASCII ranges used in the specification. The model covers finite, acyclic inputs with a nonnil heading and nonnil link pointers. A nil text interface is ignored. Allocation and link metadata are outside the claim. [Model](../../../../../lean/GoLean/Go/Doc/Comment/HeadingDefaultID.lean)

On pinned Go 1.27.0, darwin/arm64, the comparison passed all 60,317 cases. The 317 fixed inputs include every singleton byte, Unicode whitespace at the edges and in the interior, malformed UTF-8, nested link labels, and runes split across text nodes. The 60,000 randomized inputs use PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`; each seed contributes 20,000 finite headings. The driver compares native Go and the compiled Lean result with a stack-based flattening and rune-based reference. [Comparison](../../../../../difftest/go/doc/comment/heading-default-id/check.go)

The reviewer control passed five native cases. A whitespace-collapsing formatter produced `hdr-Go_Doc` for `" Go  Doc "`; the pinned implementation preserved the two interior positions and returned `hdr-Go__Doc`. The control asserts both outcomes. [Reviewer control](controls/HeadingDefaultID/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=Heading.DefaultID
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/go/doc/comment/controls/HeadingDefaultID/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `aa92dbfda431124bbce111e4b0abc6f2b7f45f22e7b13c78d6756a2078ff1a7e`

Independent revalidation checked the pinned source and registered theorem, and passed 60,317 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
