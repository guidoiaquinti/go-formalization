# Independent review of `go/token.File.Offset`

**Verdict: FAITHFUL**

The source subtracts in the Go signed word width, then clamps. The native control checks both bounds, an interior point, and the synthetic minimum signed position. The latter follows the pinned wraparound behavior already tracked in FINDINGS.md.

On pinned Go 1.27.0 darwin/arm64 the exact shared comparison passed 60,281 profiles. The independent native control runs with `go run ./coverage/packages/go/token/controls/FileLines/main.go`. The differential exercises PCG seeds (17,0), (103,0), and (2027,0) alongside its registered boundaries. [Model](../../../../lean/GoLean/Go/Token/FilePosOffset.lean) · [Comparison](../../../../difftest/go/token/file-pos-offset/check.go)

The Lean kernel rejected omitting native signed subtraction wraparound.

Evidence SHA-256: `0a08c3dd8070c1179d255dbe8aff10f5f2a3cb4386ae2dd825c8ea297746f1c6`
