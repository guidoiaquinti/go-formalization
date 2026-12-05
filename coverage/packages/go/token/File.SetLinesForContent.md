# Independent review of `go/token.File.SetLinesForContent`

**Verdict: FAITHFUL**

The source records only LF successors within the input plus the initial nonempty position. The kernel witnesses include empty input, trailing LF and consecutive internal LF with raw bytes. The native control checks CRLF, consecutive LF, non-UTF-8 bytes and nil content.

On pinned Go 1.27.0 darwin/arm64 the exact shared comparison passed 60,196 profiles. The independent native control runs with `go run ./coverage/packages/go/token/controls/FileLines/main.go`. The differential exercises PCG seeds (17,0), (103,0), and (2027,0) alongside its registered boundaries. [Model](../../../../lean/GoLean/Go/Token/FileContentMerge.lean) · [Comparison](../../../../difftest/go/token/file-content-merge/check.go)

The Lean kernel rejected using CR in place of LF.

Evidence SHA-256: `e1378f4575a268106ee90dd555e23757d6d1aac0c626d451e41abd1ff4f58802`
