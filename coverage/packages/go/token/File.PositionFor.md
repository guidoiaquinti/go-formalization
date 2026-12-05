# Independent review of `go/token.File.PositionFor`

**Verdict: FAITHFUL**

The source bypasses translation for NoPos and otherwise resolves the selected mode. A kernel witness checks both modes with a directive whose column stays unknown on a later physical line. The independent Go control observes adjusted and unadjusted outcomes.

On pinned Go 1.27.0 darwin/arm64 the exact shared comparison passed 60,168 profiles. The independent native control runs with `go run ./coverage/packages/go/token/controls/FileLines/main.go`. The differential exercises PCG seeds (17,0), (103,0), and (2027,0) alongside its registered boundaries. [Model](../../../../lean/GoLean/Go/Token/FilePosition.lean) · [Comparison](../../../../difftest/go/token/file-position/check.go)

The Lean kernel rejected ignoring the caller’s adjustment mode.

Evidence SHA-256: `5aba852fd77e03de972c16b20bd1a3c226711fb40e2d86e0e838d855edff2aa8`
