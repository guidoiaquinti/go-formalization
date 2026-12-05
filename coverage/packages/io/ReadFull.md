# Independent review of `io.ReadFull`

**Verdict: FAITHFUL**

The repaired proof equates the implementation on every finite script to an independent scan of offered-byte prefix sums. That scan caps the returned count at the buffer size on completion and classifies incomplete exhaustion, EOF, and other errors separately. The Go comparison checks request sequences, byte writes and guards, return counts, and error identity. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L329-L355) · [Lean model](../../../lean/GoLean/IO/ReadFull.lean)

The differential check passed all 100,928 shared profiles, including 50,416 direct `ReadFull` cases, on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Eleven reviewer cases exercised both read functions, including multiple successful reads, completion with an error, partial EOF, script exhaustion, and a distinct incomplete error. [Comparison](../../../difftest/io/read-full/check.go) · [Reviewer control](../../../difftest/io/read-full/review/main.go)

Earlier versions admitted three mutations. Discarding all successful progress failed profile 56. Discarding it only after the count became positive failed profile 88 and changed three one-byte successes from three bytes with no error to one byte with unexpected EOF. Suppressing incomplete non-EOF errors failed profile 112 and changed one byte with the marker error into one byte with no error. The repaired proofs reject all three. The error suppression mutation also fails the independent terminal specification when applied to both implementation and intermediate error-classification helper.

The statement models finite compliant read scripts and projects their returned count and error. Go additionally checks exact requests and byte writes. Endless zero-progress readers, malformed counts, and concurrency are outside scope.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=ReadFull
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/io/read-full/review
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 100,928 combined ReadFull and ReadAtLeast cases. The registered independent control also passed. The verdict applies to the bounded claim in the record.

[Model](../../../lean/GoLean/IO/ReadFull.lean) · [Comparison](../../../difftest/io/read-full/check.go)

Evidence SHA-256: `ae3bc4cf2222bb3dfdaa2d2b56f06391d36986d2110d73e0f6708a43ac54ff7a`
