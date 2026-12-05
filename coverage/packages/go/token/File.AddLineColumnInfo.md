# Independent review of `go/token.File.AddLineColumnInfo`

**Verdict: FAITHFUL**

The source stores the alternative entry unchanged only when its offset is in range and exceeds its predecessor. The model proves acceptance and each rejection condition. The native control observes the original directive after a duplicate and checks unknown column propagation.

On pinned Go 1.27.0 darwin/arm64 the exact shared comparison passed 60,576 profiles. The independent native control runs with `go run ./coverage/packages/go/token/controls/FileLines/main.go`. The differential exercises PCG seeds (17,0), (103,0), and (2027,0) alongside its registered boundaries. [Model](../../../../lean/GoLean/Go/Token/FileLineInfo.lean) · [Comparison](../../../../difftest/go/token/file-line-info/check.go)

The Lean kernel rejected suppressing accepted alternative entries.

Evidence SHA-256: `e7cdb70126ae7151f6ef55b3215a14389e518bddd34efbf505db988e2719f3f3`
