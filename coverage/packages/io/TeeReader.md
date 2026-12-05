# Independent review of `io.TeeReader`

**Verdict: FAITHFUL**

The pinned constructor stores the exact reader and writer interfaces. Lean proves both projections for arbitrary endpoint types. The native comparison tests freshness and absence of calls while retaining both endpoint identities, including typed nils. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L618-L625) · [Lean model](../../../lean/GoLean/IO/TeeReader.lean)

All 16 endpoint profiles passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Six reviewer constructions use endpoints that support both operations, so swapped endpoints are type-correct and disagree on four constructions. An exact replay with the Lean driver passing the tags in reverse failed on profile 1. [Comparison](../../../difftest/io/tee-reader/check.go) · [Reviewer control](../../../difftest/io/tee-reader/review/main.go)

The Lean state projects endpoint identity. Freshness and absence of calls are tested natively. Subsequent reads and writes are outside scope.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=TeeReader
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/io/tee-reader/review
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 16 endpoint profiles. The registered independent control also passed. The verdict applies to the bounded claim in the record.

[Model](../../../lean/GoLean/IO/TeeReader.lean) · [Comparison](../../../difftest/io/tee-reader/check.go)

Evidence SHA-256: `d63fff1d3ea4193388910d0ce005dc741ca242b288257311857fb5809a0718f6`
