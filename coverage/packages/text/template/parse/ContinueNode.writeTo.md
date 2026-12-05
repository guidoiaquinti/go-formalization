# Independent review of `text/template/parse.ContinueNode.writeTo`

**Verdict: FAITHFUL**

The pinned method calls String and appends the result to the supplied builder. The theorem fixes the original prefix, both delimiters and the `continue` keyword. It records a panic for an absent receiver, tree or builder. The native fixture checks that a panic preserves a live builder’s contents. Resetting the builder before writing fails the control with prefix bytes 255 and 0. [Model](../../../../lean/GoLean/Text/Template/Parse/ControlNodes.lean)

On pinned Go 1.27.0, darwin/arm64, the shared in-package comparison passed 60,240 profiles per node type. It covers 240 fixed profiles and 20,000 profiles per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The fixed cases cover nil pointers, signed metadata boundaries, canonical and noncanonical tags, and raw delimiter and builder bytes. The claim excludes copied nonzero builders, concrete addresses, concurrent mutation, allocation behavior beyond observed copy distinctness, and panic payload. [Comparison](../../../../difftest/text/template/parse/control-nodes/check.go)

The source-overlay control passed four fixed profiles on unmodified Go and rejected all eight individual method mutations at their expected output witnesses. [Reviewer control](controls/ControlNodes/main.go)

Run `make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ContinueNode.writeTo`. Replay the control with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./coverage/packages/text/template/parse/controls/ControlNodes/main.go`.

Evidence SHA-256: `792a3ce0dee7cc3a0516c6ac14da31e54792f49dc69b429efbb2fa5c3643a3a2`
