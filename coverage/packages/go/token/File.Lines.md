# Independent review of `go/token.File.Lines`

**Verdict: FAITHFUL**

The source copies the stored slice descriptor. The theorem fixes modeled offsets, capacity, and nullability. The native control checks backing identity and capacity on the accepted table and distinguishes empty from nil.

On pinned Go 1.27.0 darwin/arm64 the exact shared comparison passed 60,006 profiles. The independent native control runs with `go run ./coverage/packages/go/token/controls/FileLines/main.go`. The differential exercises PCG seeds (17,0), (103,0), and (2027,0) alongside its registered boundaries. [Model](../../../../lean/GoLean/Go/Token/FileLines.lean) · [Comparison](../../../../difftest/go/token/file-lines/check.go)

The Lean kernel rejected returning a nil table unconditionally.

Evidence SHA-256: `78b769630a799b1069fd6f1c57516901025a16f915722f2fb2ba4229c7cd6a5c`
