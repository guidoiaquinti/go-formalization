# Independent review of `go/token.File.AddLine`

**Verdict: FAITHFUL**

Strict predecessor ordering and size bounds determine whether an offset is appended. The native case appends 8, then attempts prior, duplicate, and end offsets. The branch proofs check acceptance and both rejection paths.

On pinned Go 1.27.0 darwin/arm64 the exact shared comparison passed 60,224 profiles. The independent native control runs with `go run ./coverage/packages/go/token/controls/FileLines/main.go`. The differential exercises PCG seeds (17,0), (103,0), and (2027,0) alongside its registered boundaries. [Model](../../../../lean/GoLean/Go/Token/FileLineUpdates.lean) · [Comparison](../../../../difftest/go/token/file-line-updates/check.go)

The Lean kernel rejected suppressing accepted appends.

Evidence SHA-256: `99476d72cce88f85b5ea82569e571151b507643466ca1342cd8770d1dc8c10c1`
