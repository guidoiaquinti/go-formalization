# Independent review of `go/token.File.Pos`

**Verdict: FAITHFUL**

The source clamps the offset before adding the base. The proofs cover lower clamp, interior, and upper clamp. The native case checks all three using base 11 and size 12.

On pinned Go 1.27.0 darwin/arm64 the exact shared comparison passed 60,281 profiles. The independent native control runs with `go run ./coverage/packages/go/token/controls/FileLines/main.go`. The differential exercises PCG seeds (17,0), (103,0), and (2027,0) alongside its registered boundaries. [Model](../../../../lean/GoLean/Go/Token/FilePosOffset.lean) · [Comparison](../../../../difftest/go/token/file-pos-offset/check.go)

The Lean kernel rejected omitting the clamp.

Evidence SHA-256: `13306a58d281f2e7fbfd320c6af59428153f2676c01dee1ce8d2abfb6332c3fd`
