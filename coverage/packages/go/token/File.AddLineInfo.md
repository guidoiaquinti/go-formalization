# Independent review of `go/token.File.AddLineInfo`

**Verdict: FAITHFUL**

The source calls the column-aware method with column one. The delegation theorem fixes that value. The native case checks the legacy column exactly at the directive boundary and rejects a directive at the file end.

On pinned Go 1.27.0 darwin/arm64 the exact shared comparison passed 60,576 profiles. The independent native control runs with `go run ./coverage/packages/go/token/controls/FileLines/main.go`. The differential exercises PCG seeds (17,0), (103,0), and (2027,0) alongside its registered boundaries. [Model](../../../../lean/GoLean/Go/Token/FileLineInfo.lean) · [Comparison](../../../../difftest/go/token/file-line-info/check.go)

The Lean kernel rejected supplying column zero to the delegate.

Evidence SHA-256: `d2bcf94852e6ee77a81cf4dd19d6ddbb3b6e2d73bf99c1682b990879fc3064d8`
