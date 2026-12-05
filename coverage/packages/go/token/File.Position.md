# Independent review of `go/token.File.Position`

**Verdict: FAITHFUL**

The source delegates to PositionFor with adjusted mode enabled. The theorem fixes that mode. The native control checks the legacy directive’s adjusted filename, line and column.

On pinned Go 1.27.0 darwin/arm64 the exact shared comparison passed 60,168 profiles. The independent native control runs with `go run ./coverage/packages/go/token/controls/FileLines/main.go`. The differential exercises PCG seeds (17,0), (103,0), and (2027,0) alongside its registered boundaries. [Model](../../../../lean/GoLean/Go/Token/FilePosition.lean) · [Comparison](../../../../difftest/go/token/file-position/check.go)

The Lean kernel rejected selecting the unadjusted mode.

Evidence SHA-256: `d4f2c4798e33aae11caf2ec65f436f574271040a68a89aab2bf7646ac66ad65b`
