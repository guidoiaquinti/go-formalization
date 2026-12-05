# Independent review of `go/token.File.Line`

**Verdict: FAITHFUL**

The source projects the adjusted position’s line. The proof pins that projection and the NoPos result. The native control checks adjusted line 80 rather than the physical line and checks NoPos.

On pinned Go 1.27.0 darwin/arm64 the exact shared comparison passed 60,168 profiles. The independent native control runs with `go run ./coverage/packages/go/token/controls/FileLines/main.go`. The differential exercises PCG seeds (17,0), (103,0), and (2027,0) alongside its registered boundaries. [Model](../../../../lean/GoLean/Go/Token/FilePosition.lean) · [Comparison](../../../../difftest/go/token/file-position/check.go)

The Lean kernel rejected using the physical line number.

Evidence SHA-256: `8994ec6029abcfb49b1df0706db25a97e8a48f360938261ab5df68fee649b818`
