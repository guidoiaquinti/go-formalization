# Independent review of `archive/zip.Writer.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `9d9e6a48a85ea9e10a1f6a226fa66352f7253bbd6d5c8a3a2d7bab28ac3ed555`

Reviewed pinned Go 1.27.0 `src/archive/zip/writer.go:534`. The source opens the raw bytes before touching destination preparation. It passes a shallow value copy of the header to CreateRaw, so scalar mutations leave the source header intact while Extra retains its backing. It forwards exact errors from all three stages. A normal EOF on a short source is a successful copy. An explicit read error can still leave accepted bytes, and a short destination write retains the accepted prefix. The native control places a failing previous writer behind an invalid source header and confirms that preparation was skipped.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/archive/zip/writer-copy` matched 36 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. `go run ./difftest/archive/zip/writer-copy/review` passed ten independent literal cases and rejected ten alternatives. Two supplemental native checks verify error precedence and the exact byte prefix retained after a short write. [Independent control](../../../../difftest/archive/zip/writer-copy/review/main.go)
