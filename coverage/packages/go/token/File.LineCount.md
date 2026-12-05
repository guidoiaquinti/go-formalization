# Independent review of `go/token.File.LineCount`

**Verdict: FAITHFUL**

The source takes the length of the current line table. The theorem fixes that count independently of capacity. The native control checks both a two-entry, eight-capacity table and a nil table.

On pinned Go 1.27.0 darwin/arm64 the exact shared comparison passed 60,006 profiles. The independent native control runs with `go run ./coverage/packages/go/token/controls/FileLines/main.go`. The differential exercises PCG seeds (17,0), (103,0), and (2027,0) alongside its registered boundaries. [Model](../../../../lean/GoLean/Go/Token/FileLines.lean) · [Comparison](../../../../difftest/go/token/file-lines/check.go)

The Lean kernel rejected counting capacity instead of length.

Evidence SHA-256: `8ad4df660a9de2817d4dc67779b7e5e3a10c080213ffe3406a66c77b0a4c89e3`
