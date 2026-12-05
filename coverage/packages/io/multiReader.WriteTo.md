# Independent review of `io.multiReader.WriteTo`

**Verdict: FAITHFUL**

The pinned wrapper allocates a 32,768-byte buffer and forwards the helper result. The theorems fix the buffer size and relate the returned tuple to the helper. Changing the allocation size in Lean to 16,384 fails the size theorem. With the default buffer, the native control observed one buffer address during reads from both the outer and nested reader in each transfer, and checked a partial writer failure followed by a successful retry. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/io/multi.go#L44-L46) · [Lean model](../../../lean/GoLean/IO/MultiReader.lean)

The comparison exhausted 85 deterministic scripts per entry point on Go 1.27.0 on darwin/arm64. The scripts use zero to three nested readers returning zero or one byte and EOF or an error. Failing scripts are replayed to check retry. The native control adds a partial writer failure with a nonzero count. [Comparison](../../../difftest/io/multi-reader-transfer/check.go) · [Reviewer control](../../../difftest/io/multi-reader-transfer/review/main.go)

The models describe nonnegative counts whose total fits an int64. Buffer identity and retention of actual reader objects are checked in Go. Delegated transfer internals and concurrent calls are outside the claim.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=multiReader.WriteTo
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/io/multi-reader-transfer/review
```

Evidence SHA-256: `166ac5fac88a478a589595faf6436446682b4372dc2d11de6779f568580e29e3`
