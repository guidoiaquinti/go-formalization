# Independent review of `go/token.File.End`

**Verdict: FAITHFUL**

The source adds stored base and size. The model proves this projection and that a missing receiver produces no result. The control checks the nontrivial base 11 plus size 12 and a nil-receiver panic.

On pinned Go 1.27.0 darwin/arm64 the exact shared comparison passed 60,254 profiles. The independent native control runs with `go run ./coverage/packages/go/token/controls/FileLines/main.go`. The differential exercises PCG seeds (17,0), (103,0), and (2027,0) alongside its registered boundaries. [Model](../../../../lean/GoLean/Go/Token/FileEndDisplay.lean) · [Comparison](../../../../difftest/go/token/file-end-display/check.go)

The Lean kernel rejected using size alone.

Evidence SHA-256: `d15837fabcb97580f24b52e37647a683c99f177721db0ee55dd1857cce7ce1f3`
