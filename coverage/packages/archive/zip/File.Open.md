# Independent review of `archive/zip.File.Open`

**Verdict: FAITHFUL**

Evidence SHA-256: `5c5da5b44204eee48ec6f486d3ebf6901b4bff2e4f208553d233f1cf91a13321`

The source reads and validates the local header before any name or method dispatch. For slash-terminated names, it selects an EOF or ErrFormat reader using the uncompressed size. For other names it selects the local decompressor if present, falls back to the global registry, and returns ErrAlgorithm when both are absent. A successful callback receives a section at the absolute body offset of compressed length. The descriptor flag adds a 16-byte section directly after the compressed data. The model follows these branches and reuses the reviewed header decode, registry and flag models. The theorems establish the early header error, slash branch and callback or algorithm outcomes. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/archive/zip/reader.go#L217-L257)

The Go overlay observes exact errors, one header read at the expected offset, directory Read and Close, callback identity and count, the simulated callback section, and optional descriptor section. It also checks the checksum reader's original File pointer and freshly initialized IEEE CRC32 state. The claim covers initial setup for normally returning callbacks and representable nonnegative section ranges. Later payload and checksum processing is outside scope.

Go 1.27.0 darwin/arm64 and Lean agreed on 1,080 boundary setups and 60,000 sampled setups across seeds 17, 2718 and 65537. The independent control exercised two concrete mutations. For a slash-terminated file with compressed size nine and uncompressed size zero, pinned Go returns an EOF reader. Dispatching on compressed size incorrectly gives ErrFormat. With body start 38, compressed size nine and uncompressed size 20, pinned Go puts the descriptor at 47. Using the uncompressed size instead gives 58.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/file-open/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/file-open/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
