# Independent review of `archive/zip.FileInfoHeader`

**Verdict: FAITHFUL**

Evidence SHA-256: `7b134a007576d0647f09bc052b17bf9aa1c2ddd7921573a5ddd726059c0f1c2c`

Reviewed pinned Go 1.27.0 `src/archive/zip/struct.go:208`. The source reads Size, Name, ModTime and Mode in that order and exactly once each. Signed Size is converted to uint64 before the legacy size saturates. The existing mode and DOS time models are reused, with UTC civil fields supplied to Lean. Native fixtures verify UTC identity, callback order and zero-value fields. The independent cases distinguish pre-1980 DOS wrapping, odd-second truncation, an ignored input time zone, unsigned conversion of negative sizes, and the 32-bit saturation boundary.

On darwin/arm64 the targeted Lean executable built successfully. `go run ./difftest/archive/zip/file-info-header` compared 1,152 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. `go run ./difftest/archive/zip/file-info-header/review` passed four independently specified Go and Lean rows and rejected four altered header results. The scope uses initialized FileInfo callbacks and excludes callback panics or side effects other than the observed call trace. [Independent control](../../../../difftest/archive/zip/file-info-header/review/main.go)
