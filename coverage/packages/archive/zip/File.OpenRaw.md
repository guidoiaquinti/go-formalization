# Independent review of `archive/zip.File.OpenRaw`

**Verdict: FAITHFUL**

Evidence SHA-256: `a04e18a3f7b088b6b6c49dbcaf803b4456ee1c8da60bb7d50ab52e0b6b7af945`

I compared the wrapper with pinned Go. The error from the local header reader returns with a nil reader. On success the wrapper passes the same backing reader, the absolute body start and the compressed size to the section constructor. The Lean theorems cover error propagation and the projected offset and size for representable, nonnegative ranges. The overlay checks the original error identity and backing reader, plus first-read clipping, empty EOF and raw payload bytes. The Lean model leaves subsequent section reads to the delegated implementation.

Pinned Go and Lean agreed on 360 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The reviewer fixture selected the first two payload bytes from an archive with different compressed and uncompressed sizes. A mutant using the uncompressed size and a mutant using the header offset both failed the fixture.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/open-raw/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
