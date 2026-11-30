# Independent review of `archive/zip.Reader.Open`

**Verdict: FAITHFUL**

Evidence SHA-256: `16b081054efe0bc9c11a5952354f0c8fe58e1d077ad46d9eb5e394c02cbf03fe`

Reviewed pinned Go 1.27.0 `src/archive/zip/reader.go:873`. The source initializes the file list before fs.ValidPath, including for invalid requests. The checked path error retains the exact request, operation and cause. Regular entries delegate to File.Open, with the Store data and exact ErrAlgorithm checked directly. Directory results expose the immediate child window in sorted order. The native control verifies exact index pointer and backing slice for root, nested and synthesized directories. Literal cases distinguish trailing slash, invalid UTF-8, dot-dot, raw backslash, NUL, duplicate first-entry behavior and a missing path.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/archive/zip/reader-open` matched 144 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. `go run ./difftest/archive/zip/reader-open/review` passed thirteen independent literal cases, rejected thirteen alternatives, and checked three native child windows. Scope projects the existing index and File.Open semantics and observes a fresh reader for the differential. [Independent control](../../../../difftest/archive/zip/reader-open/review/main.go)
