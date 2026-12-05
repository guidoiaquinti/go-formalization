# Independent review of `text/template/parse.ContinueNode.String`

**Verdict: FAITHFUL**

The pinned method concatenates both stored delimiter strings around the literal `continue`. The theorem fixes that exact byte sequence and records a panic when the receiver or tree is nil. Omitting the left delimiter fails the control with its two-byte left delimiter, including byte 254. [Model](../../../../lean/GoLean/Text/Template/Parse/ControlNodes.lean)

On pinned Go 1.27.0, darwin/arm64, the shared in-package comparison passed 60,240 profiles per node type. It covers 240 fixed profiles and 20,000 profiles per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The fixed cases cover nil pointers, signed metadata boundaries, canonical and noncanonical tags, and raw delimiter and builder bytes. The claim excludes copied nonzero builders, concrete addresses, concurrent mutation, allocation behavior beyond observed copy distinctness, and panic payload. [Comparison](../../../../difftest/text/template/parse/control-nodes/check.go)

The source-overlay control passed four fixed profiles on unmodified Go and rejected all eight individual method mutations at their expected output witnesses. [Reviewer control](controls/ControlNodes/main.go)

Run `make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ContinueNode.String`. Replay the control with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./coverage/packages/text/template/parse/controls/ControlNodes/main.go`.

Evidence SHA-256: `4fce32a92df403df30646cc01fbcac3bf8d165f93c7d41bd647f24656bed0a18`
