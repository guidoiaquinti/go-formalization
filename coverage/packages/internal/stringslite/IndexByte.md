# Independent review of `internal/stringslite.IndexByte`

**Verdict: FAITHFUL**

## Pinned-source revalidation

The paired theorems characterize the first raw-byte occurrence and absence. After a two-byte UTF-8 character, the native test returns byte offset 2 for the first of two 0xff bytes and distinguishes the last-offset result 3.

`make diff TARGET=internal/stringslite` passed on Go 1.27.0, darwin/arm64. The shared comparison covered 337 boundary pairs and 60,000 raw-byte samples per declaration using PCG seeds `(17,0)`, `(103,0)`, and `(2027,0)`. The native reviewer control passed ten fixtures and a long-search miss, and each of the ten modeled mutant outputs differed from its expected result.

Evidence SHA-256: `f4e901c13aa4d3b8db849bf9c68c9e1595c2dba6edfddb06e2f083daba4a7185`

Independent revalidation passed 60,337 raw-byte profiles per declaration and the shared native control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 comparison passed 60,337 raw-byte pairs per declaration. Ten reviewer fixtures and the long-search miss case passed.

Previous evidence digest `0a735f16d23a3435214383604c20325ab1b72a6e877e19a06df1f40105f44908`.


## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. The shared comparison agreed on 60,337 raw-byte pairs per declaration. The native reviewer control checked ten distinct mutations and a long search miss.

Previous evidence digest `7886ee7a1d6f641047147471f0484875998af72ca4956217fd1abbc262d9ae17`.


The paired theorems characterize the first raw-byte occurrence and absence. With a two-byte UTF-8 character before a repeated 0xff byte, the native control expects offset 2 and rejects returning the last matching offset 3. The model abstracts the architecture-specific search implementation. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/internal/stringslite/strings.go#L24-L26) · [Lean model](../../../../lean/GoLean/Strings/ByteSearch.lean)

The shared comparison covers 337 boundary rows and 60,000 raw-byte samples per declaration from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. It compares the Lean result with a byte-level reference and directly calls the pinned standard library declaration in an overlay. The independent native control checks a targeted case and rejects the corresponding mutant output. [Comparison](../../../../difftest/internal/stringslite/hasprefix/check.go) · [Reviewer control](../../../../difftest/internal/stringslite/hasprefix/review/main.go)

```sh
make diff TARGET=internal/stringslite PACKAGE=internal/stringslite SYMBOL=IndexByte
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/internal/stringslite/hasprefix/review
```

I rechecked the pinned Go implementation against the registered model and theorem and replayed the shared comparison with `make diff TARGET=internal/stringslite` on Go 1.27.0, darwin/arm64. All 60,337 raw-byte pairs per declaration agreed. The control passed ten native cases, rejected ten mutant outputs, and passed the long-search miss case.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `76f535e0847782daf339d64f173fa6e4237bf7f9ef0e9bb5981a0a8a626450b2`.
