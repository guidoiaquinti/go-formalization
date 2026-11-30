# Independent review of `archive/zip.fileWriter.Write`

**Verdict: FAITHFUL**

Evidence SHA-256: `9f70caa9dc5b9064beed01d1b1bd5a13b895bcff1aa06d17f19f25345d458600`

Reviewed pinned Go 1.27.0 `src/archive/zip/writer.go:631`. A closed writer reports the closed-file error before inspecting or calling its backend. Raw writes forward the original bytes without changing the raw count or IEEE CRC. Nonraw writes hash the full input before the callback, including an input whose callback accepts only a prefix and returns an error. The raw count adds the accepted count independently of the error. The direct control distinguishes full-input CRC from successful-prefix CRC and crosses the signed counter boundary.

On darwin/arm64 the targeted Lean executable built successfully. `go run ./difftest/archive/zip/file-writer` compared 4,096 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. `go run ./difftest/archive/zip/file-writer/review` passed five independently specified Go and Lean rows and rejected nine altered outcomes. Scope covers the scripted backend and initialized receiver state. [Independent control](../../../../difftest/archive/zip/file-writer/review/main.go)
