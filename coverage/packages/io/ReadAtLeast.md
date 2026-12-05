# Independent review of `io.ReadAtLeast`

**Verdict: FAITHFUL**

The repaired proof equates the implementation to an independent prefix-sum scan for any finite script and signed threshold. The specification distinguishes no-read thresholds, first completion, incomplete errors, and exhaustion. It caps the count at buffer length and preserves a completing read beyond the threshold. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L329-L347) · [Lean model](../../../lean/GoLean/IO/ReadFull.lean)

The shared comparison passed all 100,928 profiles, including 50,512 direct `ReadAtLeast` cases, on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Eleven reviewer cases exercised both read functions and checked the exact Go requests, guarded writes, and error identities against independent expectations. [Comparison](../../../difftest/io/read-full/check.go) · [Reviewer control](../../../difftest/io/read-full/review/main.go)

The prior proofs admitted discarding progress once a count became positive, changing five bytes into four on a five-byte buffer with threshold three and a script returning one byte, one byte, then three with a marker error. They also admitted suppressing that marker when the first read returned one byte and stopped before the threshold. The repaired script proof rejects both mutations, as well as the earlier mutation that discarded all successful progress.

The statement models finite compliant read scripts and projects their returned count and error. Go additionally checks exact requests and byte writes. Endless zero-progress readers, malformed counts, and concurrency are outside scope.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=ReadAtLeast
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/io/read-full/review
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 100,928 combined ReadFull and ReadAtLeast cases. The registered independent control also passed. The verdict applies to the bounded claim in the record.

[Model](../../../lean/GoLean/IO/ReadFull.lean) · [Comparison](../../../difftest/io/read-full/check.go)

Evidence SHA-256: `daf6709ff86c8105c09f5dd89858e754d74b2dbe8a613875ad4115d327562829`
