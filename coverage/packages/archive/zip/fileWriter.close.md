# Independent review of `archive/zip.fileWriter.close`

**Verdict: FAITHFUL**

Evidence SHA-256: `d0fa2cf2e564a02b89046d61375a77e83deda9173ee33e458797a6611b297b22`

Reviewed pinned Go 1.27.0 `src/archive/zip/writer.go:642`. The declaration marks the writer closed before callbacks, rejects repeated closure, and bypasses the compressor for raw entries while preserving their header. A compressor error returns before header updates and descriptor output. Successful compressor closure updates counts and CRC and can populate both saturated legacy fields and reader version 45. An error writing the descriptor leaves those updates visible. The independent cases compare both literal descriptor widths and the exact callback error categories.

On darwin/arm64 the targeted Lean executable built successfully. `go run ./difftest/archive/zip/file-writer` compared 4,096 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. `go run ./difftest/archive/zip/file-writer/review` passed five independently specified Go and Lean rows and rejected nine altered outcomes. Scope covers the scripted backend and initialized receiver state. [Independent control](../../../../difftest/archive/zip/file-writer/review/main.go)
