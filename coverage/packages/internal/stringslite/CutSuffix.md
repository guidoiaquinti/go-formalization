# Independent review of `internal/stringslite.CutSuffix`

**Verdict: FAITHFUL**

## Pinned-source revalidation

The source returns the original string and false on a miss, or drops exactly the matching suffix and returns true. The theorem characterizes success by byte concatenation. The native control verifies that removing a final 0xff preserves the preceding NUL.

`make diff TARGET=internal/stringslite` passed on Go 1.27.0, darwin/arm64. The shared comparison covered 337 boundary pairs and 60,000 raw-byte samples per declaration using PCG seeds `(17,0)`, `(103,0)`, and `(2027,0)`. The native reviewer control passed ten fixtures and a long-search miss, and each of the ten modeled mutant outputs differed from its expected result.

Evidence SHA-256: `3e8c3913a21d1231b91317973bb4ce3dece6adae856ecd601f650047fdfafdb4`

Independent revalidation passed 60,337 raw-byte profiles per declaration and the shared native control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 comparison passed 60,337 raw-byte pairs per declaration. Ten reviewer fixtures and the long-search miss case passed.

Previous evidence digest `1be036a46f001045bceda9935cc91935d09fb3503e3414aaa874101fcfd47ade`.


## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. The shared comparison agreed on 60,337 raw-byte pairs per declaration. The native reviewer control checked ten distinct mutations and a long search miss.

Previous evidence digest `dee2d9fe7976cbb982830be5bf9ff3c37d135293660e242a90776601f845f796`.


The proof characterizes a successful cut by an exact byte decomposition and preserves the original on a miss. The native control removes the last raw byte of a two-byte string and rejects removing the opposite end. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/internal/stringslite/strings.go#L94-L99) · [Lean model](../../../../lean/GoLean/Strings/CutSuffix.lean)

The shared comparison covers 337 boundary rows and 60,000 raw-byte samples per declaration from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. It compares the Lean result with a byte-level reference and directly calls the pinned standard library declaration in an overlay. The independent native control checks a targeted case and rejects the corresponding mutant output. [Comparison](../../../../difftest/internal/stringslite/hasprefix/check.go) · [Reviewer control](../../../../difftest/internal/stringslite/hasprefix/review/main.go)

```sh
make diff TARGET=internal/stringslite PACKAGE=internal/stringslite SYMBOL=CutSuffix
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/internal/stringslite/hasprefix/review
```

I rechecked the pinned Go implementation against the registered model and theorem and replayed the shared comparison with `make diff TARGET=internal/stringslite` on Go 1.27.0, darwin/arm64. All 60,337 raw-byte pairs per declaration agreed. The control passed ten native cases, rejected ten mutant outputs, and passed the long-search miss case.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `86d8b9c52105c4aa278363c9dea17a950bcd8687ab3dac768efd838cdb68db52`.
