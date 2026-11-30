# Independent review of `archive/zip.File.DataOffset`

**Verdict: FAITHFUL**

Evidence SHA-256: `01258dd079ae388d9888b315c0a5e034404c73c6fa558c9ab1b709aae82e6712`

The Go wrapper returns the recorded header offset plus the body offset. The delegated function first reads 30 bytes at the header offset, then validates the signature, then adds the two little-endian lengths to the fixed header size. The Lean branches preserve the same order and use 64-bit addition. The Go fixture separately asserts the single read's location and size and checks the identity of its injected error. The model represents that error by a failure token. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/archive/zip/reader.go#L207-L214) · [Delegated function](https://github.com/golang/go/blob/go1.27.0/src/archive/zip/reader.go#L338-L353)

The differential exercised 375 boundary cases and 60,000 sampled headers with seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The reviewer fixture used offset 9 and distinct high and low length bytes. Pinned Go returned 1579 and the big-endian mutant returned 1069.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/data-offset/review
```

## Independent re-review on 2026-11-28

The revised model delegates to the separately modeled and tested private helper, then adds the header offset as a 64-bit word only on success. The three wrapper theorems still check read-error propagation, signature rejection and the complete sum. The Go overlay verifies zero on error, error identity, one correctly sized read at the expected location, and signed 64-bit arithmetic on success, including wraparound. The full comparison replay agreed for 375 boundary cases and 60,000 samples with seeds 17, 2718 and 65537. The shared reviewer control still rejects the wrapper's big-endian mutant at the value recorded above and now also tests the private helper.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
