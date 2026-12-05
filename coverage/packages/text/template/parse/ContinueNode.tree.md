# Independent review of `text/template/parse.ContinueNode.tree`

**Verdict: FAITHFUL**

The pinned method returns the stored tree pointer without inspecting the pointed-to value. The theorem preserves the projected identity token and distinguishes a nil stored pointer from a nil receiver panic. The native fixture builds two distinct pointers with equal tree data. Returning nil fails the control where the original pointer has token 1. [Model](../../../../lean/GoLean/Text/Template/Parse/ControlNodes.lean)

On pinned Go 1.27.0, darwin/arm64, the shared in-package comparison passed 60,240 profiles per node type. It covers 240 fixed profiles and 20,000 profiles per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The fixed cases cover nil pointers, signed metadata boundaries, canonical and noncanonical tags, and raw delimiter and builder bytes. The claim excludes copied nonzero builders, concrete addresses, concurrent mutation, allocation behavior beyond observed copy distinctness, and panic payload. [Comparison](../../../../difftest/text/template/parse/control-nodes/check.go)

The source-overlay control passed four fixed profiles on unmodified Go and rejected all eight individual method mutations at their expected output witnesses. [Reviewer control](controls/ControlNodes/main.go)

Run `make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ContinueNode.tree`. Replay the control with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./coverage/packages/text/template/parse/controls/ControlNodes/main.go`.

Evidence SHA-256: `c74776859e578fd6bd9f6e07338e8f447f06b7e1e639a74e39ec831705d495b4`
