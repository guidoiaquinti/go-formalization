# Independent review of `text/template/parse.ContinueNode.Copy`

**Verdict: FAITHFUL**

The pinned helper calls the tree constructor with the stored position and line and therefore does not dereference the tree pointer. The theorem covers receiver panic and the projected fresh copy with canonical tag 22, exact position and line, and original tree token. The native fixture checks distinct allocation and equal tree pointer. Returning the receiver as its own copy preserves neither the fresh identity nor the canonical tag in the control with input tag 6. [Model](../../../../lean/GoLean/Text/Template/Parse/ControlNodes.lean)

On pinned Go 1.27.0, darwin/arm64, the shared in-package comparison passed 60,240 profiles per node type. It covers 240 fixed profiles and 20,000 profiles per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The fixed cases cover nil pointers, signed metadata boundaries, canonical and noncanonical tags, and raw delimiter and builder bytes. The claim excludes copied nonzero builders, concrete addresses, concurrent mutation, allocation behavior beyond observed copy distinctness, and panic payload. [Comparison](../../../../difftest/text/template/parse/control-nodes/check.go)

The source-overlay control passed four fixed profiles on unmodified Go and rejected all eight individual method mutations at their expected output witnesses. [Reviewer control](controls/ControlNodes/main.go)

Run `make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ContinueNode.Copy`. Replay the control with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./coverage/packages/text/template/parse/controls/ControlNodes/main.go`.

Evidence SHA-256: `f9c1210e47596b3648ec6bf9604a5fa843f178fdd32afc029664230b965e9202`
