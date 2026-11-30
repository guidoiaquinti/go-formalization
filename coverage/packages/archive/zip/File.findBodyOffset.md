# Independent review of `archive/zip.File.findBodyOffset`

**Verdict: FAITHFUL**

Evidence SHA-256: `a5bf9627162cca8f1cfe53e8db24a34bab46c220fe07ce70f1dd0fceac255c4a`

The pinned helper makes one 30-byte read at the local header offset and returns its error before checking any bytes. After a successful read, it checks the file-header signature, skips to byte 26 and reads two unsigned little-endian lengths. Both lengths and the fixed header fit in an int on supported architectures. The Lean model checks the same signature bytes and proves the read-failure, invalid-signature and complete-header results. The model abstracts the ReaderAt call and error identity. The same-package Go test calls the private helper directly, and independently checks the read offset, read length, call count and identity of any returned error. [Pinned Go implementation](https://github.com/golang/go/blob/go1.27.0/src/archive/zip/reader.go#L338-L352)

The comparison matched the body offset and status for 375 boundary cases and 60,000 sampled headers with seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The control requests a local header at offset 9 with filename length 513 and extra-field length 1027. Pinned Go returns the relative body offset 1570. A mutant that adds the header's archive position returns 1579 and is rejected.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/data-offset/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/data-offset/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
