# Independent review of `go/token.File.SetLines`

**Verdict: FAITHFUL**

The source validates the entire proposed table before publishing it. The model accepts sorted offsets and preserves the prior table on duplicates and out-of-size entries. The native control distinguishes those outcomes and checks accepted backing identity and empty-table nilness.

On pinned Go 1.27.0 darwin/arm64 the exact shared comparison passed 60,224 profiles. The independent native control runs with `go run ./coverage/packages/go/token/controls/FileLines/main.go`. The differential exercises PCG seeds (17,0), (103,0), and (2027,0) alongside its registered boundaries. [Model](../../../../lean/GoLean/Go/Token/FileLineUpdates.lean) · [Comparison](../../../../difftest/go/token/file-line-updates/check.go)

The Lean kernel rejected accepting duplicates.

Evidence SHA-256: `b3dfe0575b0f56da39472724bd1c642b181b7296077a5f0e7665aeaad1f55ca0`
